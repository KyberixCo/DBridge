package sshbridge

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"oramcp/backend/models"
)

type testServer struct {
	addr        string
	hostKey     ssh.Signer
	listener    net.Listener
	connections atomic.Int32
	mu          sync.Mutex
	commands    []string
	conns       []net.Conn
	sftpRoot    string // working directory of the "sftp" subsystem
}

// startServer runs a minimal SSH server: "echo X" prints X, "fail" exits 3,
// "sleep" blocks until killed, "flood" writes 1 MiB, "secret" checks env is empty.
func startServer(t *testing.T, password string, authorized ssh.PublicKey) *testServer {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	hostKey, _ := ssh.NewSignerFromKey(priv)
	config := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, pw []byte) (*ssh.Permissions, error) {
			if password != "" && string(pw) == password {
				return nil, nil
			}
			return nil, errors.New("denied")
		},
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if authorized != nil && string(key.Marshal()) == string(authorized.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("denied")
		},
	}
	config.AddHostKey(hostKey)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.EvalSymlinks(t.TempDir())
	s := &testServer{addr: l.Addr().String(), hostKey: hostKey, listener: l, sftpRoot: root}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, conn)
			s.mu.Unlock()
			go s.serve(conn, config)
		}
	}()
	return s
}

func (s *testServer) dropAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.conns {
		c.Close()
	}
	s.conns = nil
}

func (s *testServer) serve(conn net.Conn, config *ssh.ServerConfig) {
	sconn, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	s.connections.Add(1)
	defer sconn.Close()
	go func() {
		for r := range reqs {
			if r.WantReply {
				_ = r.Reply(r.Type == "keepalive@openssh.com", nil)
			}
		}
	}()
	for newChan := range chans {
		ch, requests, err := newChan.Accept()
		if err != nil {
			continue
		}
		go func() {
			defer ch.Close()
			for req := range requests {
				switch req.Type {
				case "subsystem":
					if len(req.Payload) < 4 || string(req.Payload[4:]) != "sftp" {
						_ = req.Reply(false, nil)
						continue
					}
					_ = req.Reply(true, nil)
					go func() {
						for range requests {
						}
					}()
					srv, err := sftp.NewServer(ch, sftp.WithServerWorkingDirectory(s.sftpRoot))
					if err == nil {
						_ = srv.Serve()
						_ = srv.Close()
					}
					return
				case "exec":
					cmd := string(req.Payload[4:])
					s.mu.Lock()
					s.commands = append(s.commands, cmd)
					s.mu.Unlock()
					_ = req.Reply(true, nil)
					status := uint32(0)
					switch {
					case strings.HasPrefix(cmd, "echo "):
						_, _ = ch.Write([]byte(strings.TrimPrefix(cmd, "echo ") + "\n"))
					case cmd == "fail":
						_, _ = ch.Stderr().Write([]byte("boom\n"))
						status = 3
					case cmd == "flood":
						_, _ = ch.Write(make([]byte, 1<<20))
					case cmd == "sleep":
						for r := range requests {
							if r.Type == "signal" {
								return
							}
						}
						return
					}
					payload := make([]byte, 4)
					binary.BigEndian.PutUint32(payload, status)
					_, _ = ch.SendRequest("exit-status", false, payload)
					return
				default:
					// Refuse pty, env, x11, agent forwarding.
					_ = req.Reply(false, nil)
				}
			}
		}()
	}
}

func profileFor(s *testServer, auth string) models.SSHProfile {
	host, portStr, _ := net.SplitHostPort(s.addr)
	port, _ := strconv.Atoi(portStr)
	return models.SSHProfile{
		ID: "h1", Name: "test", Host: host, Port: port, Username: "agent", AuthMethod: auth,
		HostKeyFingerprint: ssh.FingerprintSHA256(s.hostKey.PublicKey()), MCPEnabled: true,
		Policy: models.DefaultSSHPolicy(),
	}
}

func TestExecWithPasswordAndPooling(t *testing.T) {
	server := startServer(t, "pw", nil)
	m := NewManager()
	defer m.Close()
	p := profileFor(server, models.SSHAuthPassword)
	creds := Credentials{Password: "pw"}
	for i := 0; i < 3; i++ {
		res, err := m.Exec(context.Background(), p, creds, "echo hello")
		if err != nil {
			t.Fatal(err)
		}
		if res.ExitCode != 0 || res.Stdout != "hello\n" {
			t.Fatalf("unexpected result %+v", res)
		}
	}
	if n := server.connections.Load(); n != 1 {
		t.Fatalf("expected one pooled connection, got %d", n)
	}
	res, err := m.Exec(context.Background(), p, creds, "fail")
	if err != nil || res.ExitCode != 3 || res.Stderr != "boom\n" {
		t.Fatalf("exit status not propagated: %+v %v", res, err)
	}
}

func TestExecWithPPKKeyAndReconnect(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(priv)
	server := startServer(t, "", signer.PublicKey())
	ppk := encodePPK(t, 3, priv, "phrase")
	m := NewManager()
	defer m.Close()
	p := profileFor(server, models.SSHAuthKey)
	creds := Credentials{PrivateKey: string(ppk), Passphrase: "phrase"}
	if _, err := m.Exec(context.Background(), p, creds, "echo a"); err != nil {
		t.Fatal(err)
	}
	server.dropAll()
	time.Sleep(50 * time.Millisecond)
	res, err := m.Exec(context.Background(), p, creds, "echo b")
	if err != nil || res.Stdout != "b\n" {
		t.Fatalf("did not reconnect: %+v %v", res, err)
	}
	if server.connections.Load() != 2 {
		t.Fatalf("expected a fresh connection, got %d", server.connections.Load())
	}
}

func TestHostKeyPinning(t *testing.T) {
	server := startServer(t, "pw", nil)
	m := NewManager()
	defer m.Close()
	p := profileFor(server, models.SSHAuthPassword)

	p.HostKeyFingerprint = ""
	if _, err := m.Exec(context.Background(), p, Credentials{Password: "pw"}, "echo x"); !errors.Is(err, ErrHostKeyNotTrusted) {
		t.Fatalf("untrusted host accepted: %v", err)
	}
	p.HostKeyFingerprint = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if _, err := m.Exec(context.Background(), p, Credentials{Password: "pw"}, "echo x"); !errors.Is(err, ErrHostKeyMismatch) {
		t.Fatalf("mismatched host accepted: %v", err)
	}
	server.mu.Lock()
	ran := len(server.commands)
	server.mu.Unlock()
	if ran != 0 {
		t.Fatal("command reached an untrusted host")
	}

	// Test reports the fingerprint without authenticating.
	p.HostKeyFingerprint = ""
	res := m.Test(context.Background(), p, Credentials{Password: "pw"})
	if res.HostKeyStatus != "unknown" || res.Authenticated || res.HostKeyFingerprint != ssh.FingerprintSHA256(server.hostKey.PublicKey()) {
		t.Fatalf("unexpected test result: %+v", res)
	}
	p.HostKeyFingerprint = res.HostKeyFingerprint
	res = m.Test(context.Background(), p, Credentials{Password: "pw"})
	if !res.Success || res.HostKeyStatus != "trusted" || !res.Authenticated {
		t.Fatalf("trusted test failed: %+v", res)
	}
	res = m.Test(context.Background(), p, Credentials{Password: "wrong"})
	if res.Success || res.HostKeyStatus != "trusted" {
		t.Fatalf("bad password accepted: %+v", res)
	}
}

func TestTimeoutKillsCommandAndOutputIsCapped(t *testing.T) {
	server := startServer(t, "pw", nil)
	m := NewManager()
	defer m.Close()
	p := profileFor(server, models.SSHAuthPassword)
	p.Policy.TimeoutSeconds = 1
	p.Policy.MaxOutputKB = 1
	start := time.Now()
	res, err := m.Exec(context.Background(), p, Credentials{Password: "pw"}, "sleep")
	if err != nil || !res.TimedOut || time.Since(start) > 5*time.Second {
		t.Fatalf("timeout not enforced: %+v %v", res, err)
	}
	res, err = m.Exec(context.Background(), p, Credentials{Password: "pw"}, "flood")
	if err != nil || len(res.Stdout) != 1024 || !res.StdoutTruncated || res.StdoutBytes != 1<<20 {
		t.Fatalf("output not capped: len=%d %+v %v", len(res.Stdout), res.StdoutTruncated, err)
	}
}

func TestRateLimit(t *testing.T) {
	server := startServer(t, "pw", nil)
	m := NewManager()
	defer m.Close()
	p := profileFor(server, models.SSHAuthPassword)
	p.Policy.MaxCommandsPerMinute = 2
	for i := 0; i < 2; i++ {
		if _, err := m.Exec(context.Background(), p, Credentials{Password: "pw"}, "echo x"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.Exec(context.Background(), p, Credentials{Password: "pw"}, "echo x"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("rate limit not enforced: %v", err)
	}
}

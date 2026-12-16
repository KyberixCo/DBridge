package sshbridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"oramcp/backend/models"
)

// Credentials are the secrets for one profile, resolved from the OS keychain.
type Credentials struct {
	Password   string
	PrivateKey string
	Passphrase string
}

// ExecResult is the outcome of one remote command.
type ExecResult struct {
	ExitCode        int    `json:"exitCode"`
	Signal          string `json:"signal,omitempty"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdoutTruncated,omitempty"`
	StderrTruncated bool   `json:"stderrTruncated,omitempty"`
	StdoutBytes     int64  `json:"stdoutBytes"`
	StderrBytes     int64  `json:"stderrBytes"`
	DurationMs      int64  `json:"durationMs"`
	TimedOut        bool   `json:"timedOut,omitempty"`
}

// Errors that callers may surface to users or agents.
var (
	ErrHostKeyNotTrusted = errors.New("host key is not trusted yet: test the connection in DBridge and confirm its fingerprint")
	ErrHostKeyMismatch   = errors.New("REMOTE HOST KEY CHANGED: the server presented a different key than the pinned fingerprint; connection refused (possible man-in-the-middle)")
	ErrRateLimited       = errors.New("rate limit reached for this SSH host; retry later")
	ErrManagerClosed     = errors.New("SSH manager is closed")
)

// Manager pools authenticated SSH connections per profile. It is safe for concurrent use.
type Manager struct {
	DialTimeout        time.Duration
	KeepAliveInterval  time.Duration
	IdleTimeout        time.Duration
	MaxSessionsPerHost int
	KnownHostsPath     string

	mu       sync.Mutex
	clients  map[string]*pooledClient
	limiters map[string]*rateWindow
	closed   bool
}

type pooledClient struct {
	client   *ssh.Client
	cacheKey string
	sessions chan struct{}
	lastUsed atomic.Int64
	done     chan struct{}
	once     sync.Once
}

func (p *pooledClient) close() {
	p.once.Do(func() {
		close(p.done)
		_ = p.client.Close()
	})
}

// NewManager creates a manager with conservative defaults.
func NewManager() *Manager {
	home, _ := os.UserHomeDir()
	return &Manager{
		DialTimeout:        10 * time.Second,
		KeepAliveInterval:  30 * time.Second,
		IdleTimeout:        10 * time.Minute,
		MaxSessionsPerHost: 4,
		KnownHostsPath:     filepath.Join(home, ".ssh", "known_hosts"),
		clients:            make(map[string]*pooledClient),
		limiters:           make(map[string]*rateWindow),
	}
}

// Close terminates every pooled connection.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	clients := m.clients
	m.clients = make(map[string]*pooledClient)
	m.mu.Unlock()
	for _, c := range clients {
		c.close()
	}
}

// Invalidate drops the pooled connection for a profile (after edits, deletion or errors).
func (m *Manager) Invalidate(profileID string) {
	m.mu.Lock()
	c := m.clients[profileID]
	delete(m.clients, profileID)
	m.mu.Unlock()
	if c != nil {
		c.close()
	}
}

func addr(p models.SSHProfile) string {
	port := p.Port
	if port <= 0 {
		port = 22
	}
	return net.JoinHostPort(strings.TrimSpace(p.Host), strconv.Itoa(port))
}

func cacheKey(p models.SSHProfile, c Credentials) string {
	h := sha256.New()
	for _, part := range []string{p.ID, addr(p), p.Username, p.AuthMethod, p.HostKeyFingerprint, c.Password, c.PrivateKey, c.Passphrase} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func authMethods(p models.SSHProfile, c Credentials) ([]ssh.AuthMethod, error) {
	switch p.AuthMethod {
	case models.SSHAuthKey:
		if c.PrivateKey == "" {
			return nil, errors.New("no private key stored for this SSH profile")
		}
		signer, err := ParsePrivateKey([]byte(c.PrivateKey), []byte(c.Passphrase))
		if err != nil {
			return nil, fmt.Errorf("could not load private key: %w", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	case models.SSHAuthPassword, "":
		if c.Password == "" {
			return nil, errors.New("no password stored for this SSH profile")
		}
		password := c.Password
		return []ssh.AuthMethod{
			ssh.Password(password),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, echos []bool) ([]string, error) {
				// Answer only a single hidden prompt; anything else (OTP, multi-step) needs a human.
				if len(questions) == 0 {
					return nil, nil
				}
				if len(questions) != 1 || echos[0] {
					return nil, errors.New("interactive authentication challenge is not supported")
				}
				return []string{password}, nil
			}),
		}, nil
	default:
		return nil, fmt.Errorf("unsupported SSH auth method %q", p.AuthMethod)
	}
}

// PinnedHostKey accepts only the key whose SHA256 fingerprint was confirmed by the operator.
func PinnedHostKey(fingerprint string) ssh.HostKeyCallback {
	return func(_ string, _ net.Addr, key ssh.PublicKey) error {
		if strings.TrimSpace(fingerprint) == "" {
			return ErrHostKeyNotTrusted
		}
		if ssh.FingerprintSHA256(key) != strings.TrimSpace(fingerprint) {
			return ErrHostKeyMismatch
		}
		return nil
	}
}

func (m *Manager) dial(ctx context.Context, p models.SSHProfile, auth []ssh.AuthMethod, hostKey ssh.HostKeyCallback) (*ssh.Client, error) {
	if strings.TrimSpace(p.Host) == "" || strings.TrimSpace(p.Username) == "" {
		return nil, errors.New("SSH profile requires host and username")
	}
	timeout := m.DialTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout+5*time.Second)
	defer cancel()
	dialer := net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr(p))
	if err != nil {
		return nil, fmt.Errorf("could not reach %s: %w", addr(p), err)
	}
	// Bound the handshake; ssh.ClientConfig.Timeout only covers the TCP dial.
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	config := &ssh.ClientConfig{
		User:            p.Username,
		Auth:            auth,
		HostKeyCallback: hostKey,
		Timeout:         timeout,
		ClientVersion:   "SSH-2.0-DBridge",
	}
	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr(p), config)
	stop()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return ssh.NewClient(sshConn, chans, reqs), nil
}

func (m *Manager) get(ctx context.Context, p models.SSHProfile, c Credentials) (*pooledClient, error) {
	key := cacheKey(p, c)
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, ErrManagerClosed
	}
	if existing := m.clients[p.ID]; existing != nil {
		if existing.cacheKey == key {
			select {
			case <-existing.done:
			default:
				m.mu.Unlock()
				return existing, nil
			}
		}
		delete(m.clients, p.ID)
		go existing.close()
	}
	m.mu.Unlock()

	auth, err := authMethods(p, c)
	if err != nil {
		return nil, err
	}
	client, err := m.dial(ctx, p, auth, PinnedHostKey(p.HostKeyFingerprint))
	if err != nil {
		return nil, err
	}
	max := m.MaxSessionsPerHost
	if max <= 0 {
		max = 4
	}
	pooled := &pooledClient{client: client, cacheKey: key, sessions: make(chan struct{}, max), done: make(chan struct{})}
	pooled.lastUsed.Store(time.Now().UnixNano())

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		pooled.close()
		return nil, ErrManagerClosed
	}
	if raced := m.clients[p.ID]; raced != nil && raced.cacheKey == key {
		m.mu.Unlock()
		pooled.close()
		return raced, nil
	}
	m.clients[p.ID] = pooled
	m.mu.Unlock()
	go m.maintain(p.ID, pooled)
	go func() {
		_ = client.Wait() // returns when the transport dies
		m.mu.Lock()
		if m.clients[p.ID] == pooled {
			delete(m.clients, p.ID)
		}
		m.mu.Unlock()
		pooled.close()
	}()
	return pooled, nil
}

// maintain sends keepalives and closes idle connections.
func (m *Manager) maintain(id string, p *pooledClient) {
	interval := m.KeepAliveInterval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-ticker.C:
		}
		idle := time.Since(time.Unix(0, p.lastUsed.Load()))
		if m.IdleTimeout > 0 && idle > m.IdleTimeout && len(p.sessions) == 0 {
			m.drop(id, p)
			return
		}
		reply := make(chan error, 1)
		go func() {
			_, _, err := p.client.SendRequest("keepalive@openssh.com", true, nil)
			reply <- err
		}()
		select {
		case err := <-reply:
			if err != nil {
				m.drop(id, p)
				return
			}
		case <-time.After(15 * time.Second):
			m.drop(id, p)
			return
		case <-p.done:
			return
		}
	}
}

func (m *Manager) drop(id string, p *pooledClient) {
	m.mu.Lock()
	if m.clients[id] == p {
		delete(m.clients, id)
	}
	m.mu.Unlock()
	p.close()
}

type rateWindow struct {
	mu    sync.Mutex
	times []time.Time
}

func (m *Manager) allow(id string, perMinute int) bool {
	m.mu.Lock()
	w := m.limiters[id]
	if w == nil {
		w = &rateWindow{}
		m.limiters[id] = w
	}
	m.mu.Unlock()
	w.mu.Lock()
	defer w.mu.Unlock()
	cutoff := time.Now().Add(-time.Minute)
	kept := w.times[:0]
	for _, t := range w.times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	w.times = kept
	if perMinute > 0 && len(w.times) >= perMinute {
		return false
	}
	w.times = append(w.times, time.Now())
	return true
}

// cappedBuffer keeps the first limit bytes and counts the rest so a chatty command
// can never exhaust memory or stall the remote side.
type cappedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
	total int64
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.total += int64(len(p))
	if room := b.limit - b.buf.Len(); room > 0 {
		if len(p) > room {
			b.buf.Write(p[:room])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

func (b *cappedBuffer) result() (string, bool, int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.ToValidUTF8(b.buf.String(), "�"), b.total > int64(b.buf.Len()), b.total
}

// Exec runs one command on a pinned, authenticated host. The command is never
// retried after it may have started; only failures to open a session are retried.
func (m *Manager) Exec(ctx context.Context, p models.SSHProfile, c Credentials, command string) (*ExecResult, error) {
	policy := NormalizePolicy(p.Policy)
	if !m.allow(p.ID, policy.MaxCommandsPerMinute) {
		return nil, ErrRateLimited
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(policy.TimeoutSeconds)*time.Second)
	defer cancel()

	var pooled *pooledClient
	var session *ssh.Session
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		pooled, err = m.get(ctx, p, c)
		if err != nil {
			return nil, err
		}
		select {
		case pooled.sessions <- struct{}{}:
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for a free SSH session: %w", ctx.Err())
		}
		session, err = pooled.client.NewSession()
		if err == nil {
			break
		}
		<-pooled.sessions
		m.drop(p.ID, pooled) // stale transport: reconnect once
	}
	if err != nil {
		return nil, fmt.Errorf("could not open SSH session: %w", err)
	}
	defer func() { <-pooled.sessions }()
	defer session.Close()
	pooled.lastUsed.Store(time.Now().UnixNano())

	limit := policy.MaxOutputKB * 1024
	stdout := &cappedBuffer{limit: limit}
	stderr := &cappedBuffer{limit: limit}
	session.Stdout, session.Stderr = stdout, stderr
	session.Stdin = eofReader{}

	start := time.Now()
	done := make(chan error, 1)
	if err := session.Start(command); err != nil {
		return nil, fmt.Errorf("could not start remote command: %w", err)
	}
	go func() { done <- session.Wait() }()

	result := &ExecResult{}
	select {
	case err = <-done:
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGKILL)
		_ = session.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		result.TimedOut = true
		result.ExitCode = -1
		err = nil
	}
	result.DurationMs = time.Since(start).Milliseconds()
	result.Stdout, result.StdoutTruncated, result.StdoutBytes = stdout.result()
	result.Stderr, result.StderrTruncated, result.StderrBytes = stderr.result()
	pooled.lastUsed.Store(time.Now().UnixNano())

	if err != nil {
		var exitErr *ssh.ExitError
		var missing *ssh.ExitMissingError
		switch {
		case errors.As(err, &exitErr):
			result.ExitCode = exitErr.ExitStatus()
			result.Signal = exitErr.Signal()
		case errors.As(err, &missing):
			result.ExitCode = -1
		default:
			m.drop(p.ID, pooled)
			return result, fmt.Errorf("SSH transport error: %w", err)
		}
	}
	return result, nil
}

type eofReader struct{}

func (eofReader) Read([]byte) (int, error) { return 0, io.EOF }

// Test connects to the host. If the host key is not pinned (or differs) the
// handshake is aborted before any credential is sent, and the presented key is
// reported so the operator can verify and trust it.
func (m *Manager) Test(ctx context.Context, p models.SSHProfile, c Credentials) models.SSHTestResult {
	start := time.Now()
	result := models.SSHTestResult{}
	var presented ssh.PublicKey
	hostKey := func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		presented = key
		result.HostKeyFingerprint = ssh.FingerprintSHA256(key)
		result.HostKeyAlgorithm = key.Type()
		result.KnownHostsMatch = m.knownHostsMatch(hostname, remote, key)
		return PinnedHostKey(p.HostKeyFingerprint)(hostname, remote, key)
	}
	auth, err := authMethods(p, c)
	if err != nil {
		// Still fetch the host key so it can be trusted before credentials are fixed.
		auth = []ssh.AuthMethod{}
	}
	client, dialErr := m.dial(ctx, p, auth, hostKey)
	result.LatencyMs = time.Since(start).Milliseconds()
	switch {
	case presented == nil && dialErr != nil:
		result.Message = dialErr.Error()
		return result
	case errors.Is(dialErr, ErrHostKeyMismatch):
		result.HostKeyStatus = "mismatch"
		result.Message = ErrHostKeyMismatch.Error()
		return result
	case errors.Is(dialErr, ErrHostKeyNotTrusted):
		result.HostKeyStatus = "unknown"
		result.Message = "Host reachable. Verify this fingerprint out of band and trust it before credentials are sent."
		return result
	}
	result.HostKeyStatus = "trusted"
	if err != nil {
		result.Message = err.Error()
		return result
	}
	if dialErr != nil {
		result.Message = "Authentication failed: " + dialErr.Error()
		return result
	}
	defer client.Close()
	result.Authenticated = true
	result.ServerVersion = string(client.ServerVersion())
	result.Success = true
	result.Message = "Connected and authenticated; host key matches the pinned fingerprint."
	return result
}

func (m *Manager) knownHostsMatch(hostname string, remote net.Addr, key ssh.PublicKey) bool {
	if m.KnownHostsPath == "" {
		return false
	}
	if _, err := os.Stat(m.KnownHostsPath); err != nil {
		return false
	}
	callback, err := knownhosts.New(m.KnownHostsPath)
	if err != nil {
		return false
	}
	return callback(hostname, remote, key) == nil
}

package sshbridge

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"hash"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/ssh"
)

func sshString(b []byte) []byte {
	out := make([]byte, 4+len(b))
	binary.BigEndian.PutUint32(out, uint32(len(b)))
	copy(out[4:], b)
	return out
}

func sshMPInt(n *big.Int) []byte {
	b := n.Bytes()
	if len(b) > 0 && b[0]&0x80 != 0 {
		b = append([]byte{0}, b...)
	}
	return sshString(b)
}

func lines(b []byte) (int, string) {
	enc := base64.StdEncoding.EncodeToString(b)
	var out []string
	for len(enc) > 64 {
		out = append(out, enc[:64])
		enc = enc[64:]
	}
	out = append(out, enc)
	return len(out), strings.Join(out, "\n")
}

// encodePPK writes a PuTTY key file following the published PPK v2/v3 format,
// so the parser is exercised against independently assembled files.
func encodePPK(t *testing.T, version int, key crypto.Signer, passphrase string) []byte {
	t.Helper()
	sshPub, err := ssh.NewPublicKey(key.Public())
	if err != nil {
		t.Fatal(err)
	}
	algorithm := sshPub.Type()
	public := sshPub.Marshal()
	var private []byte
	switch k := key.(type) {
	case *rsa.PrivateKey:
		private = append(append(append(sshMPInt(k.D), sshMPInt(k.Primes[0])...), sshMPInt(k.Primes[1])...), sshMPInt(k.Precomputed.Qinv)...)
	case ed25519.PrivateKey:
		private = sshString(k.Seed())
	case *ecdsa.PrivateKey:
		private = sshMPInt(k.D)
	}
	encryption := "none"
	comment := "test-key"
	var cipherKey, iv, macKey []byte
	var newMAC func() hash.Hash
	header := ""
	if passphrase != "" {
		encryption = "aes256-cbc"
		pad := aes.BlockSize - len(private)%aes.BlockSize
		if version == 2 && pad == aes.BlockSize {
			pad = 0
		}
		padding := make([]byte, pad)
		_, _ = rand.Read(padding)
		private = append(private, padding...)
	}
	if version == 2 {
		newMAC = sha1.New
		mk := sha1.Sum(append([]byte("putty-private-key-file-mac-key"), passphrase...))
		macKey = mk[:]
		if passphrase != "" {
			a := sha1.Sum(append([]byte{0, 0, 0, 0}, passphrase...))
			b := sha1.Sum(append([]byte{0, 0, 0, 1}, passphrase...))
			cipherKey, iv = append(a[:], b[:]...)[:32], make([]byte, 16)
		}
	} else {
		newMAC = sha256.New
		macKey = []byte{}
		if passphrase != "" {
			salt := make([]byte, 16)
			_, _ = rand.Read(salt)
			derived := argon2.IDKey([]byte(passphrase), salt, 2, 1024, 1, 80)
			cipherKey, iv, macKey = derived[:32], derived[32:48], derived[48:]
			header = fmt.Sprintf("Key-Derivation: Argon2id\nArgon2-Memory: 1024\nArgon2-Passes: 2\nArgon2-Parallelism: 1\nArgon2-Salt: %s\n", hex.EncodeToString(salt))
		}
	}
	mac := hmac.New(newMAC, macKey)
	for _, f := range [][]byte{[]byte(algorithm), []byte(encryption), []byte(comment), public, private} {
		mac.Write(sshString(f))
	}
	sum := mac.Sum(nil)
	if passphrase != "" {
		block, _ := aes.NewCipher(cipherKey)
		encrypted := make([]byte, len(private))
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted, private)
		private = encrypted
	}
	pubN, pubL := lines(public)
	privN, privL := lines(private)
	return []byte(fmt.Sprintf("PuTTY-User-Key-File-%d: %s\r\nEncryption: %s\r\nComment: %s\r\nPublic-Lines: %d\r\n%s\r\n%sPrivate-Lines: %d\r\n%s\r\nPrivate-MAC: %s\r\n",
		version, algorithm, encryption, comment, pubN, pubL, header, privN, privL, hex.EncodeToString(sum)))
}

func testKeys(t *testing.T) map[string]crypto.Signer {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	_, edKey, _ := ed25519.GenerateKey(rand.Reader)
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ec384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	return map[string]crypto.Signer{"rsa": rsaKey, "ed25519": edKey, "p256": ecKey, "p384": ec384}
}

func TestPPKRoundTrip(t *testing.T) {
	for name, key := range testKeys(t) {
		want, _ := ssh.NewPublicKey(key.Public())
		for _, version := range []int{2, 3} {
			for _, pass := range []string{"", "correct horse"} {
				t.Run(fmt.Sprintf("%s/v%d/encrypted=%v", name, version, pass != ""), func(t *testing.T) {
					file := encodePPK(t, version, key, pass)
					signer, err := ParsePrivateKey(file, []byte(pass))
					if err != nil {
						t.Fatal(err)
					}
					if ssh.FingerprintSHA256(signer.PublicKey()) != ssh.FingerprintSHA256(want) {
						t.Fatal("public key mismatch")
					}
					info, err := InspectPrivateKey(file, nil)
					if err != nil || info.Encrypted != (pass != "") || !strings.HasPrefix(info.Format, "ppk-v") {
						t.Fatalf("inspect: %+v %v", info, err)
					}
					if pass != "" {
						if _, err := ParsePrivateKey(file, nil); !errors.Is(err, ErrPassphraseRequired) {
							t.Fatalf("missing passphrase: %v", err)
						}
						if _, err := ParsePrivateKey(file, []byte("wrong")); !errors.Is(err, ErrWrongPassphrase) {
							t.Fatalf("wrong passphrase: %v", err)
						}
					}
				})
			}
		}
	}
}

func TestPPKTamperingIsDetected(t *testing.T) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	file := string(encodePPK(t, 3, key, ""))
	tampered := strings.Replace(file, "Comment: test-key", "Comment: evil-key", 1)
	if _, err := ParsePrivateKey([]byte(tampered), nil); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("tampered PPK accepted: %v", err)
	}
}

func TestOpenSSHAndPEMKeys(t *testing.T) {
	_, edKey, _ := ed25519.GenerateKey(rand.Reader)
	block, err := ssh.MarshalPrivateKeyWithPassphrase(edKey, "c", []byte("pw"))
	if err != nil {
		t.Fatal(err)
	}
	encrypted := pem.EncodeToMemory(block)
	if _, err := ParsePrivateKey(encrypted, nil); !errors.Is(err, ErrPassphraseRequired) {
		t.Fatalf("expected passphrase required, got %v", err)
	}
	if _, err := ParsePrivateKey(encrypted, []byte("nope")); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("expected wrong passphrase, got %v", err)
	}
	if _, err := ParsePrivateKey(encrypted, []byte("pw")); err != nil {
		t.Fatal(err)
	}
	rsaKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	pkcs1 := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)})
	info, err := InspectPrivateKey(pkcs1, nil)
	if err != nil || info.Format != FormatPEM || info.KeyType != "ssh-rsa" {
		t.Fatalf("pem: %+v %v", info, err)
	}
	if _, err := ParsePrivateKey([]byte("hello"), nil); err == nil {
		t.Fatal("garbage accepted")
	}
}

// TestPuTTYgenCompatibility runs only where PuTTY's puttygen is installed.
func TestPuTTYgenCompatibility(t *testing.T) {
	puttygen, err := exec.LookPath("puttygen")
	if err != nil {
		t.Skip("puttygen not installed")
	}
	dir := t.TempDir()
	for _, typ := range []string{"ed25519", "rsa", "ecdsa"} {
		for _, version := range []string{"2", "3"} {
			out := filepath.Join(dir, typ+version+".ppk")
			passFile := filepath.Join(dir, "pass")
			_ = os.WriteFile(passFile, []byte("s3cret\n"), 0600)
			cmd := exec.Command(puttygen, "-t", typ, "-o", out, "--new-passphrase", passFile, "--ppk-param", "version="+version)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("puttygen: %v %s", err, b)
			}
			data, _ := os.ReadFile(out)
			if _, err := ParsePrivateKey(data, []byte("s3cret")); err != nil {
				t.Errorf("%s v%s: %v", typ, version, err)
			}
		}
	}
}

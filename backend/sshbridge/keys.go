package sshbridge

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"math/big"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/ssh"
)

// Key formats recognised by ParsePrivateKey.
const (
	FormatOpenSSH = "openssh"
	FormatPEM     = "pem"
	FormatPPK2    = "ppk-v2"
	FormatPPK3    = "ppk-v3"
)

// MaxPrivateKeySize bounds imported key files; real keys are a few KiB.
const MaxPrivateKeySize = 64 * 1024

// ErrPassphraseRequired is returned when an encrypted key is parsed without a passphrase.
var ErrPassphraseRequired = errors.New("the private key is encrypted: a passphrase is required")

// ErrWrongPassphrase is returned when the passphrase does not decrypt the key.
var ErrWrongPassphrase = errors.New("the passphrase does not match the private key")

// KeyInfo describes a private key without exposing its material.
type KeyInfo struct {
	Format          string
	Encrypted       bool
	KeyType         string
	PublicKeySHA256 string
}

// InspectPrivateKey reports the format and, when decryptable, the public fingerprint.
func InspectPrivateKey(content []byte, passphrase []byte) (KeyInfo, error) {
	info := KeyInfo{Format: detectFormat(content)}
	if info.Format == "" {
		return info, errors.New("unsupported private key format: expected OpenSSH, PEM or PuTTY .ppk")
	}
	info.Encrypted = isEncrypted(content, info.Format)
	signer, err := ParsePrivateKey(content, passphrase)
	if err != nil {
		if errors.Is(err, ErrPassphraseRequired) {
			return info, nil
		}
		return info, err
	}
	info.KeyType = signer.PublicKey().Type()
	info.PublicKeySHA256 = ssh.FingerprintSHA256(signer.PublicKey())
	return info, nil
}

// ParsePrivateKey returns a signer for OpenSSH, PEM (PKCS#1/PKCS#8/SEC1) and PuTTY PPK v2/v3 keys.
func ParsePrivateKey(content []byte, passphrase []byte) (ssh.Signer, error) {
	if len(content) == 0 {
		return nil, errors.New("private key is empty")
	}
	if len(content) > MaxPrivateKeySize {
		return nil, fmt.Errorf("private key exceeds %d bytes", MaxPrivateKeySize)
	}
	switch detectFormat(content) {
	case FormatPPK2, FormatPPK3:
		key, err := parsePPK(content, passphrase)
		if err != nil {
			return nil, err
		}
		return ssh.NewSignerFromKey(key)
	case FormatOpenSSH, FormatPEM:
		if len(passphrase) == 0 {
			signer, err := ssh.ParsePrivateKey(content)
			var missing *ssh.PassphraseMissingError
			if errors.As(err, &missing) {
				return nil, ErrPassphraseRequired
			}
			return signer, err
		}
		signer, err := ssh.ParsePrivateKeyWithPassphrase(content, passphrase)
		if err != nil {
			if errors.Is(err, x509.IncorrectPasswordError) {
				return nil, ErrWrongPassphrase
			}
			if strings.Contains(err.Error(), "not encrypted") {
				return ssh.ParsePrivateKey(content)
			}
			return nil, err
		}
		return signer, nil
	default:
		return nil, errors.New("unsupported private key format: expected OpenSSH, PEM or PuTTY .ppk")
	}
}

func detectFormat(content []byte) string {
	trimmed := bytes.TrimSpace(content)
	switch {
	case bytes.HasPrefix(trimmed, []byte("PuTTY-User-Key-File-3:")):
		return FormatPPK3
	case bytes.HasPrefix(trimmed, []byte("PuTTY-User-Key-File-2:")):
		return FormatPPK2
	case bytes.HasPrefix(trimmed, []byte("-----BEGIN OPENSSH PRIVATE KEY-----")):
		return FormatOpenSSH
	case bytes.HasPrefix(trimmed, []byte("-----BEGIN ")) && bytes.Contains(trimmed, []byte("PRIVATE KEY-----")):
		return FormatPEM
	}
	return ""
}

func isEncrypted(content []byte, format string) bool {
	switch format {
	case FormatPPK2, FormatPPK3:
		file, err := readPPK(content)
		return err == nil && file.encryption != "none"
	case FormatPEM:
		return bytes.Contains(content, []byte("ENCRYPTED"))
	case FormatOpenSSH:
		_, err := ssh.ParseRawPrivateKey(content)
		var missing *ssh.PassphraseMissingError
		return errors.As(err, &missing)
	}
	return false
}

type ppkFile struct {
	version    int
	algorithm  string
	encryption string
	comment    string
	public     []byte
	private    []byte
	mac        []byte
	kdf        string
	memory     uint32
	passes     uint32
	parallel   uint8
	salt       []byte
}

func readPPK(content []byte) (*ppkFile, error) {
	file := &ppkFile{}
	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(make([]byte, 4096), MaxPrivateKeySize)
	next := func() (string, string, error) {
		for scanner.Scan() {
			line := strings.TrimRight(scanner.Text(), "\r")
			if line == "" {
				continue
			}
			name, value, ok := strings.Cut(line, ": ")
			if !ok {
				return "", "", fmt.Errorf("malformed PPK header line")
			}
			return name, value, nil
		}
		return "", "", errors.New("unexpected end of PPK file")
	}
	readLines := func(count string) ([]byte, error) {
		n, err := strconv.Atoi(count)
		if err != nil || n < 0 || n > 1024 {
			return nil, errors.New("invalid PPK line count")
		}
		var encoded strings.Builder
		for i := 0; i < n; i++ {
			if !scanner.Scan() {
				return nil, errors.New("truncated PPK key data")
			}
			encoded.WriteString(strings.TrimSpace(scanner.Text()))
		}
		return base64.StdEncoding.DecodeString(encoded.String())
	}

	name, value, err := next()
	if err != nil {
		return nil, err
	}
	switch name {
	case "PuTTY-User-Key-File-2":
		file.version = 2
	case "PuTTY-User-Key-File-3":
		file.version = 3
	default:
		return nil, errors.New("not a PuTTY PPK v2/v3 key")
	}
	file.algorithm = value
	for {
		name, value, err = next()
		if err != nil {
			return nil, err
		}
		switch name {
		case "Encryption":
			file.encryption = value
		case "Comment":
			file.comment = value
		case "Public-Lines":
			if file.public, err = readLines(value); err != nil {
				return nil, err
			}
		case "Key-Derivation":
			file.kdf = value
		case "Argon2-Memory":
			v, err := strconv.ParseUint(value, 10, 32)
			if err != nil || v == 0 || v > 1<<21 { // at most 2 GiB
				return nil, errors.New("invalid Argon2-Memory")
			}
			file.memory = uint32(v)
		case "Argon2-Passes":
			v, err := strconv.ParseUint(value, 10, 32)
			if err != nil || v == 0 || v > 1000 {
				return nil, errors.New("invalid Argon2-Passes")
			}
			file.passes = uint32(v)
		case "Argon2-Parallelism":
			v, err := strconv.ParseUint(value, 10, 8)
			if err != nil || v == 0 {
				return nil, errors.New("invalid Argon2-Parallelism")
			}
			file.parallel = uint8(v)
		case "Argon2-Salt":
			if file.salt, err = hex.DecodeString(value); err != nil {
				return nil, errors.New("invalid Argon2-Salt")
			}
		case "Private-Lines":
			if file.private, err = readLines(value); err != nil {
				return nil, err
			}
		case "Private-MAC":
			if file.mac, err = hex.DecodeString(value); err != nil {
				return nil, errors.New("invalid Private-MAC")
			}
			if file.encryption != "none" && file.encryption != "aes256-cbc" {
				return nil, fmt.Errorf("unsupported PPK encryption %q", file.encryption)
			}
			if file.public == nil || file.private == nil {
				return nil, errors.New("PPK file is missing key data")
			}
			return file, nil
		default:
			return nil, fmt.Errorf("unexpected PPK header %q", name)
		}
	}
}

func parsePPK(content []byte, passphrase []byte) (crypto.PrivateKey, error) {
	file, err := readPPK(content)
	if err != nil {
		return nil, err
	}
	encrypted := file.encryption == "aes256-cbc"
	if encrypted && len(passphrase) == 0 {
		return nil, ErrPassphraseRequired
	}
	if !encrypted {
		passphrase = nil
	}

	var cipherKey, iv, macKey []byte
	var newMAC func() hash.Hash
	switch file.version {
	case 2:
		newMAC = sha1.New
		mk := sha1.Sum(append([]byte("putty-private-key-file-mac-key"), passphrase...))
		macKey = mk[:]
		if encrypted {
			a := sha1.Sum(append([]byte{0, 0, 0, 0}, passphrase...))
			b := sha1.Sum(append([]byte{0, 0, 0, 1}, passphrase...))
			cipherKey = append(a[:], b[:]...)[:32]
			iv = make([]byte, aes.BlockSize)
		}
	case 3:
		newMAC = sha256.New
		macKey = []byte{}
		if encrypted {
			if file.memory == 0 || file.passes == 0 || file.parallel == 0 || len(file.salt) == 0 {
				return nil, errors.New("PPK v3 key is missing Argon2 parameters")
			}
			var derived []byte
			switch file.kdf {
			case "Argon2id":
				derived = argon2.IDKey(passphrase, file.salt, file.passes, file.memory, file.parallel, 80)
			case "Argon2i":
				derived = argon2.Key(passphrase, file.salt, file.passes, file.memory, file.parallel, 80)
			default:
				return nil, fmt.Errorf("unsupported PPK key derivation %q (re-save the key in PuTTYgen with Argon2id)", file.kdf)
			}
			cipherKey, iv, macKey = derived[:32], derived[32:48], derived[48:80]
		}
	}

	private := file.private
	if encrypted {
		if len(private) == 0 || len(private)%aes.BlockSize != 0 {
			return nil, errors.New("corrupt encrypted PPK private blob")
		}
		block, err := aes.NewCipher(cipherKey)
		if err != nil {
			return nil, err
		}
		decrypted := make([]byte, len(private))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, private)
		private = decrypted
	}

	mac := hmac.New(newMAC, macKey)
	for _, field := range [][]byte{[]byte(file.algorithm), []byte(file.encryption), []byte(file.comment), file.public, private} {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(field)))
		mac.Write(length[:])
		mac.Write(field)
	}
	if subtle.ConstantTimeCompare(mac.Sum(nil), file.mac) != 1 {
		if encrypted {
			return nil, ErrWrongPassphrase
		}
		return nil, errors.New("PPK integrity check failed: the file is corrupt or was modified")
	}
	return decodePPKKey(file.algorithm, file.public, private)
}

type sshReader struct {
	data []byte
	err  error
}

func (r *sshReader) bytes() []byte {
	if r.err != nil {
		return nil
	}
	if len(r.data) < 4 {
		r.err = errors.New("truncated key blob")
		return nil
	}
	n := binary.BigEndian.Uint32(r.data)
	if uint64(n) > uint64(len(r.data)-4) {
		r.err = errors.New("truncated key blob")
		return nil
	}
	out := r.data[4 : 4+n]
	r.data = r.data[4+n:]
	return out
}

func (r *sshReader) mpint() *big.Int {
	b := r.bytes()
	if r.err != nil {
		return nil
	}
	if len(b) > 0 && b[0]&0x80 != 0 {
		r.err = errors.New("negative integer in key blob")
		return nil
	}
	return new(big.Int).SetBytes(b)
}

func decodePPKKey(algorithm string, public, private []byte) (crypto.PrivateKey, error) {
	pub := &sshReader{data: public}
	priv := &sshReader{data: private}
	if string(pub.bytes()) != algorithm {
		return nil, errors.New("PPK public key algorithm mismatch")
	}
	switch algorithm {
	case "ssh-rsa":
		e, n := pub.mpint(), pub.mpint()
		d, p, q, _ := priv.mpint(), priv.mpint(), priv.mpint(), priv.mpint()
		if pub.err != nil || priv.err != nil {
			return nil, errors.Join(pub.err, priv.err)
		}
		if !e.IsInt64() || e.Int64() > 1<<31-1 || e.Int64() < 3 {
			return nil, errors.New("unsupported RSA public exponent")
		}
		key := &rsa.PrivateKey{PublicKey: rsa.PublicKey{N: n, E: int(e.Int64())}, D: d, Primes: []*big.Int{p, q}}
		if err := key.Validate(); err != nil {
			return nil, fmt.Errorf("invalid RSA key: %w", err)
		}
		key.Precompute()
		return key, nil
	case "ssh-ed25519":
		pubKey := pub.bytes()
		seed := priv.bytes()
		if pub.err != nil || priv.err != nil {
			return nil, errors.Join(pub.err, priv.err)
		}
		if len(seed) != ed25519.SeedSize || len(pubKey) != ed25519.PublicKeySize {
			return nil, errors.New("invalid Ed25519 key length")
		}
		key := ed25519.NewKeyFromSeed(seed)
		if subtle.ConstantTimeCompare(key.Public().(ed25519.PublicKey), pubKey) != 1 {
			return nil, errors.New("Ed25519 private key does not match public key")
		}
		return key, nil
	case "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521":
		var curve elliptic.Curve
		switch algorithm {
		case "ecdsa-sha2-nistp256":
			curve = elliptic.P256()
		case "ecdsa-sha2-nistp384":
			curve = elliptic.P384()
		default:
			curve = elliptic.P521()
		}
		_ = pub.bytes() // curve identifier
		point := pub.bytes()
		d := priv.mpint()
		if pub.err != nil || priv.err != nil {
			return nil, errors.Join(pub.err, priv.err)
		}
		x, y := elliptic.Unmarshal(curve, point) //nolint:staticcheck // PPK stores an uncompressed SEC1 point.
		if x == nil {
			return nil, errors.New("invalid ECDSA public point")
		}
		key := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, D: d}
		cx, cy := curve.ScalarBaseMult(d.Bytes()) //nolint:staticcheck // consistency check only.
		if cx.Cmp(x) != 0 || cy.Cmp(y) != 0 {
			return nil, errors.New("ECDSA private key does not match public key")
		}
		return key, nil
	default:
		return nil, fmt.Errorf("unsupported PPK key algorithm %q", algorithm)
	}
}

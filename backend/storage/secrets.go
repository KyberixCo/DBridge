package storage

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

const ServiceName = "kyberix-dbridge"

// SecretManager handles native OS credential vault storage (macOS Keychain, Windows Credential Manager).
type SecretManager struct {
	service string
}

// NewSecretManager creates a SecretManager instance.
func NewSecretManager() *SecretManager {
	return &SecretManager{
		service: ServiceName,
	}
}

// SetPassword securely stores the database password in the OS Keychain/Credential Manager.
func (sm *SecretManager) SetPassword(connectionID string, password string) error {
	if connectionID == "" {
		return errors.New("connectionID cannot be empty")
	}
	if password == "" {
		// If password is empty, remove any existing key
		_ = keyring.Delete(sm.service, connectionID)
		return nil
	}
	if err := keyring.Set(sm.service, connectionID, password); err != nil {
		return fmt.Errorf("failed to save password in OS keychain: %w", err)
	}
	return nil
}

// GetPassword retrieves the database password from the OS Keychain/Credential Manager.
func (sm *SecretManager) GetPassword(connectionID string) (string, error) {
	if connectionID == "" {
		return "", errors.New("connectionID cannot be empty")
	}
	pass, err := keyring.Get(sm.service, connectionID)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", nil // no password saved
		}
		return "", fmt.Errorf("failed to retrieve password from OS keychain: %w", err)
	}
	return pass, nil
}

// DeletePassword removes a stored credential from the OS Keychain/Credential Manager.
func (sm *SecretManager) DeletePassword(connectionID string) error {
	if connectionID == "" {
		return nil
	}
	err := keyring.Delete(sm.service, connectionID)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("failed to delete password from OS keychain: %w", err)
	}
	return nil
}

// keychainChunk keeps each item below the Windows Credential Manager blob limit
// (2560 bytes) and the macOS `security` argument limits.
const keychainChunk = 1800

// SetLargeSecret stores a value of any size as numbered keychain items.
func (sm *SecretManager) SetLargeSecret(key string, value string) error {
	if key == "" {
		return errors.New("secret key cannot be empty")
	}
	if err := sm.DeleteLargeSecret(key); err != nil {
		return err
	}
	if value == "" {
		return nil
	}
	parts := 0
	for start := 0; start < len(value); start += keychainChunk {
		end := min(start+keychainChunk, len(value))
		if err := keyring.Set(sm.service, fmt.Sprintf("%s#%d", key, parts), value[start:end]); err != nil {
			_ = sm.DeleteLargeSecret(key)
			return fmt.Errorf("failed to save secret in OS keychain: %w", err)
		}
		parts++
	}
	if err := keyring.Set(sm.service, key, fmt.Sprintf("chunks:%d", parts)); err != nil {
		_ = sm.DeleteLargeSecret(key)
		return fmt.Errorf("failed to save secret in OS keychain: %w", err)
	}
	return nil
}

// GetLargeSecret reassembles a value written by SetLargeSecret.
func (sm *SecretManager) GetLargeSecret(key string) (string, error) {
	header, err := sm.GetPassword(key)
	if err != nil || header == "" {
		return "", err
	}
	var parts int
	if _, err := fmt.Sscanf(header, "chunks:%d", &parts); err != nil || parts <= 0 || parts > 64 {
		return "", errors.New("corrupt secret index in OS keychain")
	}
	var out []byte
	for i := 0; i < parts; i++ {
		part, err := keyring.Get(sm.service, fmt.Sprintf("%s#%d", key, i))
		if err != nil {
			return "", fmt.Errorf("failed to read secret from OS keychain: %w", err)
		}
		out = append(out, part...)
	}
	return string(out), nil
}

// DeleteLargeSecret removes the index and every chunk.
func (sm *SecretManager) DeleteLargeSecret(key string) error {
	header, _ := sm.GetPassword(key)
	var parts int
	if _, err := fmt.Sscanf(header, "chunks:%d", &parts); err != nil || parts > 64 {
		parts = 0
	}
	for i := 0; i < max(parts, 1); i++ {
		_ = keyring.Delete(sm.service, fmt.Sprintf("%s#%d", key, i))
	}
	return sm.DeletePassword(key)
}

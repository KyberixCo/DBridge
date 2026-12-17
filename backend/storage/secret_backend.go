package storage

import (
	"fmt"
	"os"
	"strings"

	"github.com/zalando/go-keyring"
)

// SecretStoreEnv selects the secret backend. "memory" keeps secrets in process
// memory instead of the OS vault: for development and testing only (for
// example with an isolated HOME where no keychain exists). Secrets are lost
// when the process exits. Any other value, or unset, uses the OS vault.
const SecretStoreEnv = "DBRIDGE_SECRET_STORE"

// InMemorySecrets reports whether the in-memory secret backend is active.
var InMemorySecrets bool

func init() { configureSecretBackend(os.Getenv) }

func configureSecretBackend(getenv func(string) string) {
	if strings.EqualFold(strings.TrimSpace(getenv(SecretStoreEnv)), "memory") {
		keyring.MockInit()
		InMemorySecrets = true
		fmt.Fprintf(os.Stderr, "dbridge: %s=memory: secrets are kept in memory only (development/testing); they are lost on exit\n", SecretStoreEnv)
	}
}

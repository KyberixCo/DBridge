package storage

import (
	"testing"

	"github.com/zalando/go-keyring"
)

func TestMemorySecretBackendIsOptIn(t *testing.T) {
	t.Cleanup(func() { InMemorySecrets = false })
	configureSecretBackend(func(string) string { return "" })
	if InMemorySecrets {
		t.Fatal("the OS vault must stay the default")
	}
	configureSecretBackend(func(k string) string {
		if k == SecretStoreEnv {
			return " Memory "
		}
		return ""
	})
	if !InMemorySecrets {
		t.Fatal("DBRIDGE_SECRET_STORE=memory must enable the in-memory backend")
	}
	sm := NewSecretManager()
	if err := sm.SetPassword("conn-1", "s3cret"); err != nil {
		t.Fatal(err)
	}
	if got, err := sm.GetPassword("conn-1"); err != nil || got != "s3cret" {
		t.Fatalf("round trip = %q, %v", got, err)
	}
	if err := keyring.Delete(ServiceName, "conn-1"); err != nil {
		t.Fatal(err)
	}
}

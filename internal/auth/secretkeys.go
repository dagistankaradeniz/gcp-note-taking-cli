package auth

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// secretKeyService holds Secret Keys remembered on this device
// (UNLOCK_METHODS_PLAN.md phase 2b): a Zero-Knowledge account's or a
// Vault's, per credential slot, so unlocking asks only for the
// passphrase/password. Mirrors the web's lib/rememberedSecretKey.ts.
//
// OS credential store only: unlike the login token there is no file
// fallback, so a Secret Key is never written to disk in the clear.
const secretKeyService = "quillink-cli-secret-key"

// SecretKeyScope is which Secret Key: "zk" or "vault".
type SecretKeyScope string

const (
	SecretKeyZk    SecretKeyScope = "zk"
	SecretKeyVault SecretKeyScope = "vault"
)

// ErrNoKeyring: this system has no OS credential store to remember in.
var ErrNoKeyring = errors.New("this system has no OS credential store, so the Secret Key can't be remembered")

func (s *Store) secretKeyUser(scope SecretKeyScope) string { return string(scope) + ":" + s.name }

// LoadSecretKey returns the remembered Secret Key, or "".
func (s *Store) LoadSecretKey(scope SecretKeyScope) string {
	v, err := keyring.Get(secretKeyService, s.secretKeyUser(scope))
	if err != nil {
		return ""
	}
	return v
}

// SaveSecretKey remembers formatted for this credential slot.
func (s *Store) SaveSecretKey(scope SecretKeyScope, formatted string) error {
	if err := keyring.Set(secretKeyService, s.secretKeyUser(scope), formatted); err != nil {
		return ErrNoKeyring
	}
	return nil
}

// DeleteSecretKey forgets one remembered Secret Key.
func (s *Store) DeleteSecretKey(scope SecretKeyScope) {
	_ = keyring.Delete(secretKeyService, s.secretKeyUser(scope))
}

// DeleteSecretKeys forgets both, on logout, a new login or workspace removal.
func (s *Store) DeleteSecretKeys() {
	s.DeleteSecretKey(SecretKeyZk)
	s.DeleteSecretKey(SecretKeyVault)
}

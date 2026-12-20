// Package auth handles local credential storage and the device-grant
// login flow (see CLI Access Confluence page, "Local credential storage"
// and "Authentication" sections).
package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "quillink-cli"

	// defaultName is the legacy single-credential slot used by
	// `quillink login`/`logout`/`whoami` before workspaces existed.
	// NewStore() always resolves to this name, so an existing user who
	// never touches `quillink workspace` sees no change at all.
	defaultName = "default"
)

// Store persists the CLI's credential (a PAT or a device-grant-issued
// token) in the OS credential store where available, falling back to a
// chmod 600 file -- headless Linux CI runners commonly lack a Secret
// Service daemon, so this is a real fallback path, not an edge case.
//
// Each Store is scoped to a name -- the legacy single slot ("default",
// via NewStore) or a named workspace (via NewStoreFor) -- so multiple
// environments/accounts can each hold their own credential side by side
// (see internal/workspace).
type Store struct {
	name string
}

func NewStore() *Store { return &Store{name: defaultName} }

// NewStoreFor returns a Store scoped to a named workspace's credential
// slot, independent from the legacy default slot and from every other
// workspace's slot.
func NewStoreFor(name string) *Store { return &Store{name: name} }

// Session is a stored sign-in. A `quillink login` gets a one-hour access
// token and a refresh token that is swapped for a new pair on every use
// (see Refresh); a personal access token stored as-is has neither expiry
// nor refresh token here.
type Session struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	// ExpiresAt is when the access token runs out (Unix seconds), 0 if
	// unknown.
	ExpiresAt int64 `json:"expires_at,omitempty"`
	// ClientID is the OAuth client the sign-in belongs to: a refresh must
	// name the same one.
	ClientID string `json:"client_id,omitempty"`
	// ID stays the same across refreshes, so what is cached per sign-in
	// (an unlocked Zero-Knowledge key) survives one.
	ID string `json:"id,omitempty"`
}

// refreshEarly: refresh a minute before expiry, so a request doesn't race it.
const refreshEarly = 60 * time.Second

// NeedsRefresh reports whether the access token has run out (or nearly).
func (s Session) NeedsRefresh() bool {
	return s.RefreshToken != "" && s.ExpiresAt != 0 &&
		time.Now().Add(refreshEarly).Unix() >= s.ExpiresAt
}

// Identity names the sign-in: its ID, or for a plain token the token.
func (s Session) Identity() string {
	if s.ID != "" {
		return s.ID
	}
	return s.AccessToken
}

// Save stores a plain token (a personal access token).
func (s *Store) Save(token string) error {
	return s.saveRaw(token)
}

// SaveSession stores a sign-in with its refresh token.
func (s *Store) SaveSession(sess Session) error {
	b, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("encode credential: %w", err)
	}
	return s.saveRaw(string(b))
}

// Load returns the stored access token.
func (s *Store) Load() (string, error) {
	sess, err := s.LoadSession()
	return sess.AccessToken, err
}

// LoadSession returns the stored sign-in. A plain stored token (a personal
// access token, or a login from before refresh tokens) is a Session with
// only AccessToken set.
func (s *Store) LoadSession() (Session, error) {
	raw, err := s.loadRaw()
	if err != nil {
		return Session{}, err
	}
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "{") {
		var sess Session
		if err := json.Unmarshal([]byte(raw), &sess); err != nil || sess.AccessToken == "" {
			return Session{}, errors.New("stored credential is unreadable; run `quillink login` again")
		}
		return sess, nil
	}
	return Session{AccessToken: raw}, nil
}

func (s *Store) saveRaw(value string) error {
	if err := keyring.Set(keyringService, s.name, value); err == nil {
		return nil
	}
	return s.saveToFile(value)
}

func (s *Store) loadRaw() (string, error) {
	if value, err := keyring.Get(keyringService, s.name); err == nil {
		return value, nil
	}
	return s.loadFromFile()
}

func (s *Store) Delete() error {
	_ = keyring.Delete(keyringService, s.name)
	path, err := s.credentialFilePath()
	if err != nil {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *Store) saveToFile(token string) error {
	path, err := s.credentialFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(token), 0600); err != nil {
		return fmt.Errorf("write credential file: %w", err)
	}
	return nil
}

func (s *Store) loadFromFile() (string, error) {
	path, err := s.credentialFilePath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", errors.New("not logged in")
		}
		return "", err
	}
	return string(data), nil
}

// credentialFilePath keeps the legacy default slot's path byte-for-byte
// unchanged (~/.config/quillink/credential) and puts every named
// workspace's file-fallback credential in its own file alongside it.
func (s *Store) credentialFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	if s.name == defaultName {
		return filepath.Join(home, ".config", "quillink", "credential"), nil
	}
	return filepath.Join(home, ".config", "quillink", "credentials", s.name), nil
}

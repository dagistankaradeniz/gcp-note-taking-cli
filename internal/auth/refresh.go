package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
)

// ErrSignInExpired: the refresh token was refused (expired, revoked, or
// the app was disconnected in Settings). Only a new login helps.
var ErrSignInExpired = errors.New("your sign-in has expired; run `quillink login` again")

// SessionFrom turns a token response into a stored sign-in. id carries an
// existing sign-in's ID over a refresh; empty starts a new one.
func SessionFrom(resp client.OAuthTokenResponse, clientID, id string) Session {
	if id == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		id = hex.EncodeToString(b)
	}
	sess := Session{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ClientID:     clientID,
		ID:           id,
	}
	if resp.ExpiresIn > 0 {
		sess.ExpiresAt = time.Now().Unix() + resp.ExpiresIn
	}
	return sess
}

// SessionStore is where Refresh keeps the new pair (a *Store).
type SessionStore interface {
	LoadSession() (Session, error)
	SaveSession(Session) error
}

// Refresh swaps sess's refresh token for a new pair and stores it. Each
// refresh token works once: when two quillink processes refresh at the
// same moment, the server refuses the slower one, which then finds the
// pair the other one stored and uses that.
func Refresh(c *client.Client, store SessionStore, sess Session) (Session, error) {
	if sess.RefreshToken == "" {
		return sess, ErrSignInExpired
	}
	var resp client.OAuthTokenResponse
	err := c.PostPublic("/api/oauth/device/token", client.DeviceTokenRequest{
		GrantType:    "refresh_token",
		RefreshToken: sess.RefreshToken,
		ClientID:     sess.ClientID,
	}, &resp)
	if err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.Status < 500 {
			if current, lerr := store.LoadSession(); lerr == nil &&
				current.RefreshToken != "" && current.RefreshToken != sess.RefreshToken {
				return current, nil
			}
			return sess, ErrSignInExpired
		}
		return sess, fmt.Errorf("refresh sign-in: %w", err)
	}
	next := SessionFrom(resp, sess.ClientID, sess.ID)
	if err := store.SaveSession(next); err != nil {
		return next, fmt.Errorf("save credential: %w", err)
	}
	return next, nil
}

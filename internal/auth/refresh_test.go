package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
)

type memStore struct{ sess Session }

func (m *memStore) LoadSession() (Session, error) { return m.sess, nil }
func (m *memStore) SaveSession(s Session) error   { m.sess = s; return nil }

func refreshServer(t *testing.T, status int, body any) (*httptest.Server, *client.DeviceTokenRequest) {
	t.Helper()
	got := &client.DeviceTokenRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(got)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func TestRefreshStoresNewPair(t *testing.T) {
	srv, got := refreshServer(t, http.StatusOK, client.OAuthTokenResponse{
		AccessToken: "a2", RefreshToken: "r2", ExpiresIn: 3600,
	})
	store := &memStore{}
	old := Session{AccessToken: "a1", RefreshToken: "r1", ClientID: "cli", ID: "id1"}
	next, err := Refresh(client.New(srv.URL, ""), store, old)
	if err != nil {
		t.Fatal(err)
	}
	if got.GrantType != "refresh_token" || got.RefreshToken != "r1" || got.ClientID != "cli" || got.DeviceCode != "" {
		t.Errorf("request = %+v", got)
	}
	if next.AccessToken != "a2" || next.RefreshToken != "r2" || next.ID != "id1" || store.sess != next {
		t.Errorf("session = %+v, stored %+v", next, store.sess)
	}
	if next.NeedsRefresh() {
		t.Error("a fresh hour-long token shouldn't need a refresh")
	}
}

func TestRefreshUsesPairStoredByAnotherProcess(t *testing.T) {
	srv, _ := refreshServer(t, http.StatusBadRequest, map[string]string{"detail": "invalid_grant"})
	other := Session{AccessToken: "a2", RefreshToken: "r2", ID: "id1"}
	next, err := Refresh(client.New(srv.URL, ""), &memStore{sess: other}, Session{AccessToken: "a1", RefreshToken: "r1"})
	if err != nil || next != other {
		t.Fatalf("next = %+v, err = %v", next, err)
	}
}

func TestRefreshRefusedMeansSignInExpired(t *testing.T) {
	srv, _ := refreshServer(t, http.StatusBadRequest, map[string]string{"detail": "invalid_grant"})
	sess := Session{AccessToken: "a1", RefreshToken: "r1"}
	_, err := Refresh(client.New(srv.URL, ""), &memStore{sess: sess}, sess)
	if !errors.Is(err, ErrSignInExpired) {
		t.Fatalf("err = %v", err)
	}
}

func TestNeedsRefresh(t *testing.T) {
	soon := time.Now().Add(30 * time.Second).Unix()
	if !(Session{RefreshToken: "r", ExpiresAt: soon}).NeedsRefresh() {
		t.Error("a token about to run out should refresh")
	}
	if (Session{AccessToken: "pat"}).NeedsRefresh() {
		t.Error("a plain token never refreshes")
	}
}

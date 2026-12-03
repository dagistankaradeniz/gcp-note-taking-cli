package client

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsQuillinkHost(t *testing.T) {
	for host, want := range map[string]bool{
		"note-taking-app-prod.web.app":                               true,
		"note-taking-app-staging.web.app":                            true,
		"note-taking-app-staging-1072465310677.europe-west2.run.app": true,
		"notes-collab-prod-1020593782196.europe-west2.run.app":       true,
		"someone-else.web.app":                                       false,
		"other-service.europe-west2.run.app":                         false,
		"localhost":                                                  false,
		"note-taking-app-prod.web.app.evil.example":                  false,
	} {
		if got := isQuillinkHost(host); got != want {
			t.Errorf("isQuillinkHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestHybridRequiredExpiresAndHasADevSwitch(t *testing.T) {
	host := "note-taking-app-prod.web.app"
	until, _ := time.Parse(time.DateOnly, hybridTLSRequiredUntil)
	if !hybridRequired(host, until) {
		t.Error("required on the last day")
	}
	if hybridRequired(host, until.AddDate(0, 0, 1)) {
		t.Error("fails open after the date")
	}
	if hybridRequired("localhost", until) {
		t.Error("other hosts keep Go's defaults")
	}
	t.Setenv("QUILLINK_ALLOW_CLASSICAL_TLS", "1")
	if hybridRequired(host, until) {
		t.Error("the dev switch turns it off")
	}
}

// A local TLS server limited to the given groups, and a client using the
// hybrid config that trusts it.
func handshake(t *testing.T, serverGroups []tls.CurveID, maxVersion uint16) error {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	srv.TLS = &tls.Config{CurvePreferences: serverGroups, MaxVersion: maxVersion}
	srv.StartTLS()
	defer srv.Close()
	cfg := hybridTLSConfig()
	cfg.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}}
	res, err := c.Get(srv.URL)
	if err == nil {
		_ = res.Body.Close()
		if res.TLS == nil || (res.TLS.CurveID != tls.X25519MLKEM768 && res.TLS.CurveID != tls.SecP384r1MLKEM1024) {
			t.Fatalf("negotiated %v, want a hybrid group", res.TLS.CurveID)
		}
	}
	return explainTLSError(err, true)
}

func TestHybridConfigNegotiatesAHybridGroup(t *testing.T) {
	for _, g := range hybridGroups {
		if err := handshake(t, []tls.CurveID{g}, 0); err != nil {
			t.Errorf("%v: %v", g, err)
		}
	}
}

func TestHybridConfigRefusesClassicalOnlyServers(t *testing.T) {
	if err := handshake(t, []tls.CurveID{tls.X25519, tls.CurveP256}, 0); err == nil {
		t.Error("connected to a classical-only server")
	}
	if err := handshake(t, nil, tls.VersionTLS12); err == nil {
		t.Error("connected over TLS 1.2")
	}
}

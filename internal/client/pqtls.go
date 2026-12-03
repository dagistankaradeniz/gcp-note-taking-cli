package client

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Post-quantum TLS for Quillink's own hosts (PQC_TRANSITION_PLAN.md
// Phase 3): TLS 1.3 only, and only the hybrid key exchanges, so traffic
// recorded today can't be decrypted later by a quantum computer. Other
// hosts (a custom API base, local development) keep Go's defaults.
//
// The rule switches itself off after hybridTLSRequiredUntil, so a build
// nobody updates fails open rather than breaking for good if the servers
// ever stop offering the hybrid groups. Each release should move the date
// to about 12 months out. QUILLINK_ALLOW_CLASSICAL_TLS=1 turns it off for
// development.
const hybridTLSRequiredUntil = "2027-12-31"

// hybridGroups: the CNSA-sized hybrid first, then the one Google's front
// end offers today.
var hybridGroups = []tls.CurveID{tls.SecP384r1MLKEM1024, tls.X25519MLKEM768}

// isQuillinkHost: the hosts Quillink's own services run on.
func isQuillinkHost(host string) bool {
	switch host {
	case "note-taking-app-prod.web.app", "note-taking-app-staging.web.app":
		return true
	}
	return strings.HasSuffix(host, ".run.app") &&
		(strings.HasPrefix(host, "note-taking-app-") || strings.HasPrefix(host, "notes-collab-"))
}

func hybridRequired(host string, now time.Time) bool {
	if os.Getenv("QUILLINK_ALLOW_CLASSICAL_TLS") == "1" || !isQuillinkHost(host) {
		return false
	}
	until, err := time.Parse(time.DateOnly, hybridTLSRequiredUntil)
	return err == nil && now.Before(until.AddDate(0, 0, 1))
}

// hybridTLSConfig is the client TLS config the rule applies.
func hybridTLSConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, CurvePreferences: hybridGroups}
}

// transportFor builds a transport for baseURL; keepAlive is the session's
// connection reuse (see KeepConnections).
func transportFor(baseURL string, keepAlive bool) *http.Transport {
	t := &http.Transport{DisableKeepAlives: !keepAlive, ForceAttemptHTTP2: true}
	if keepAlive {
		t.IdleConnTimeout = 20 * time.Second
	}
	if u, err := url.Parse(baseURL); err == nil && hybridRequired(u.Hostname(), time.Now()) {
		t.TLSClientConfig = hybridTLSConfig()
	}
	return t
}

// ErrNoPostQuantumTLS: the server didn't offer TLS 1.3 with a hybrid
// post-quantum key exchange.
var ErrNoPostQuantumTLS = errors.New("secure connection could not be set up: the server didn't offer post-quantum TLS. If you're on a company or school network, it may be inspecting traffic")

// explainTLSError turns a handshake refusal under the hybrid rule into
// ErrNoPostQuantumTLS; other errors pass through unchanged.
func explainTLSError(err error, strict bool) error {
	if err == nil || !strict {
		return err
	}
	var alert tls.AlertError
	var recordErr tls.RecordHeaderError
	msg := err.Error()
	if errors.As(err, &alert) || errors.As(err, &recordErr) ||
		strings.Contains(msg, "tls: handshake failure") ||
		strings.Contains(msg, "protocol version not supported") ||
		strings.Contains(msg, "no mutual") || strings.Contains(msg, "unsupported curve") {
		return fmt.Errorf("%w (%v)", ErrNoPostQuantumTLS, err)
	}
	return err
}

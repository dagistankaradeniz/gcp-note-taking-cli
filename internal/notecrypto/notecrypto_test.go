package notecrypto

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestDerive_RefusesWeakIterations(t *testing.T) {
	salt, err := GenerateSalt()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DeriveKey("password", salt, 100_000); !errors.Is(err, ErrWeakIterations) {
		t.Errorf("DeriveKey err = %v, want ErrWeakIterations", err)
	}
	if _, err := DeriveVerifierHash("password", salt, 100_000); !errors.Is(err, ErrWeakIterations) {
		t.Errorf("DeriveVerifierHash err = %v, want ErrWeakIterations", err)
	}
}

func TestPayloadVersion(t *testing.T) {
	key := make([]byte, 32)
	payload, err := encrypt(key, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if payload.V != PayloadVersion {
		t.Fatalf("new payloads carry v=%d, got %d", PayloadVersion, payload.V)
	}
	raw, _ := json.Marshal(payload)
	if !strings.Contains(string(raw), `"v":1`) {
		t.Fatalf("v not written: %s", raw)
	}

	legacy := payload
	legacy.V = 0 // written before versioning: no "v" in the JSON
	if got, err := decrypt(key, legacy); err != nil || got != "hello" {
		t.Fatalf("legacy payload: %q, %v", got, err)
	}

	future := payload
	future.V = 2
	if _, err := decrypt(key, future); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("unknown version: want ErrUnsupportedVersion, got %v", err)
	}
}

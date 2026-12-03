package notecrypto

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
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

// TestSha512Vector checks PBKDF2-HMAC-SHA512 against
// testdata/kdf_sha512_vector.json (PQC_TRANSITION_PLAN.md Phase 5), the
// same file the web, iOS, Android and backend tests check.
func TestSha512Vector(t *testing.T) {
	data, err := os.ReadFile("testdata/kdf_sha512_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Vault struct {
			Password   string `json:"password"`
			Salt       string `json:"salt"`
			Iterations int    `json:"iterations"`
			Key        string `json:"key"`
			Verifier   string `json:"verifier"`
		} `json:"vault"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	key, err := DeriveKey(v.Vault.Password, v.Vault.Salt, v.Vault.Iterations)
	if err != nil {
		t.Fatal(err)
	}
	if got := base64.StdEncoding.EncodeToString(key); got != v.Vault.Key {
		t.Errorf("key = %s, want %s", got, v.Vault.Key)
	}
	verifier, err := DeriveVerifierHash(v.Vault.Password, v.Vault.Salt, v.Vault.Iterations)
	if err != nil {
		t.Fatal(err)
	}
	if verifier != v.Vault.Verifier {
		t.Errorf("verifier = %s, want %s", verifier, v.Vault.Verifier)
	}
}

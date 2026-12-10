package zkcrypto

import (
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// formatSecretKeyForTest mirrors recoveryCredential.ts's
// generateRecoverySecretKey formatting step (base32-encode raw+checksum,
// group into 4-char blocks) -- test-only, not exported.
func formatSecretKeyForTest(raw []byte) (string, error) {
	digest := sha512.Sum512(raw)
	payload := append(append([]byte{}, raw...), digest[:secretKeyChecksumBytes]...)
	encoded := base32Encoding.EncodeToString(payload)
	var groups []string
	for i := 0; i < len(encoded); i += 4 {
		end := i + 4
		if end > len(encoded) {
			end = len(encoded)
		}
		groups = append(groups, encoded[i:end])
	}
	return strings.Join(groups, "-"), nil
}

func TestParseRecoverySecretKey_RoundTrip(t *testing.T) {
	// A key generated and formatted the same way
	// recoveryCredential.ts's generateRecoverySecretKey would (32 raw
	// bytes + 3 SHA-512 checksum bytes, base32, grouped by 4).
	raw, err := base64.StdEncoding.DecodeString(loadVector(t).Zk.SecretKeyRaw)
	if err != nil {
		t.Fatal(err)
	}
	// Checksum computed the same way ParseRecoverySecretKey expects
	// (first 3 bytes of SHA-512(raw)) -- computed independently here via the
	// package's own primitives isn't circular since we're testing the
	// parse/checksum-verify path, not re-deriving it from DeriveKek.
	formatted, err := formatSecretKeyForTest(raw)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRecoverySecretKey(formatted)
	if err != nil {
		t.Fatalf("ParseRecoverySecretKey(%q) failed: %v", formatted, err)
	}
	if base64.StdEncoding.EncodeToString(parsed) != base64.StdEncoding.EncodeToString(raw) {
		t.Errorf("round-tripped raw bytes don't match")
	}

	if _, err := ParseRecoverySecretKey("NOT-A-VALID-KEY"); err == nil {
		t.Error("expected an error for a garbage Secret Key, got nil")
	}
}

// A server can't ask for a cheaper derivation than the floor (workspace
// ZK_HARDENING_PLAN.md S7).
func TestDeriveKek_RefusesWeakKdfParams(t *testing.T) {
	secretKeyRaw := make([]byte, 16)
	salt16 := base64.StdEncoding.EncodeToString(make([]byte, 16))
	for name, params := range map[string]KdfParams{
		"pbkdf2 iterations": {Algorithm: "pbkdf2", Salt: salt16, Iterations: 599_999},
		"pbkdf2 short salt": {Algorithm: "pbkdf2", Salt: base64.StdEncoding.EncodeToString(make([]byte, 8)), Iterations: 600_000},
		"argon2id ops":      {Algorithm: "argon2id", Salt: salt16, Ops: 1, MemoryKiB: 65536},
		"argon2id memory":   {Algorithm: "argon2id", Salt: salt16, Ops: 2, MemoryKiB: 65535},
	} {
		if _, err := DeriveKek("passphrase", secretKeyRaw, params); !errors.Is(err, ErrWeakKdfParams) {
			t.Errorf("%s: err = %v, want ErrWeakKdfParams", name, err)
		}
	}
}

// The cross-client envelope v2 vector, the same one zkHardening.test.ts
// opens: key = 32 bytes of 0x07, a note title.
const v2Vector = `{"v":2,"b":"AAECAwQFBgcICQoLDA0ODw","ciphertext":"4Rma8UehjEOSUmd68sKDNLGWJRDcJEaC/qGMn6xYRh4+DDRYBwfLVXm0SJ56WUcm0DtiyrNkoBzcr/BMi+iUMQ==","iv":"AQIDBAUGBwgJCgsM","tag":"wfNPcVpVy8KTwKqQM1CeTw=="}`

func vectorKey() []byte {
	key := make([]byte, 32)
	for i := range key {
		key[i] = 7
	}
	return key
}

func TestOpener_OpensV2Vector(t *testing.T) {
	got, err := NewOpener(vectorKey(), "note").String("title", v2Vector)
	if err != nil {
		t.Fatalf("String: %v", err)
	}
	if got != "Zero-Knowledge test note" {
		t.Errorf("got %q", got)
	}
}

func TestOpener_RefusesOtherFieldTypeOrItem(t *testing.T) {
	if _, err := NewOpener(vectorKey(), "note").String("body", v2Vector); err == nil {
		t.Error("opened a title as a body")
	}
	if _, err := NewOpener(vectorKey(), "folder").String("title", v2Vector); err == nil {
		t.Error("opened a note field as a folder's")
	}
	open := NewOpener(vectorKey(), "note")
	if _, err := open.String("title", v2Vector); err != nil {
		t.Fatalf("String: %v", err)
	}
	other := strings.Replace(v2Vector, "AAECAwQFBgcICQoLDA0ODw", "AAECAwQFBgcICQoLDA0OEA", 1)
	if _, err := open.String("title", other); err == nil {
		t.Error("accepted a field carrying another item's binding id")
	}
}

func TestOpener_RefusesV1(t *testing.T) {
	v1 := `{"ciphertext":"4Rma8UehjEOSUmd68sKDNLGWJRDcJEaC","iv":"AQIDBAUGBwgJCgsM","tag":"Di9/hS0etwGjQo4NwdFzLg=="}`
	if _, err := NewOpener(vectorKey(), "note").String("title", v1); err == nil {
		t.Error("opened a v1 envelope")
	}
}

// Same table as zkHardening.test.ts.
func TestPaddedLength_PadmeBuckets(t *testing.T) {
	cases := [][2]int{{0, 64}, {63, 64}, {64, 72}, {100, 104}, {1000, 1024}, {5000, 5120}, {1_000_000, 1_015_808}}
	for _, c := range cases {
		if got := PaddedLength(c[0]); got != c[1] {
			t.Errorf("PaddedLength(%d) = %d, want %d", c[0], got, c[1])
		}
	}
}

// kdfVector is testdata/kdf_sha512_vector.json: the Phase 5
// (PQC_TRANSITION_PLAN.md) SHA-512 vectors, generated independently of
// every client with Node crypto + libsodium. The web, iOS, Android and
// backend tests check the same file.
type kdfVector struct {
	Zk struct {
		SecretKeyRaw       string `json:"secret_key_raw"`
		SecretKeyFormatted string `json:"secret_key_formatted"`
		Passphrase         string `json:"passphrase"`
		Pbkdf2             struct {
			Salt       string `json:"salt"`
			Iterations int    `json:"iterations"`
			Kek        string `json:"kek"`
			Verifier   string `json:"verifier"`
		} `json:"pbkdf2"`
		Argon2id struct {
			Salt        string `json:"salt"`
			OpsLimit    int    `json:"ops_limit"`
			MemLimitKib int    `json:"mem_limit_kib"`
			Kek         string `json:"kek"`
			Verifier    string `json:"verifier"`
		} `json:"argon2id"`
	} `json:"zk"`
	VaultV2 struct {
		Pbkdf2   struct{ Kek, Verifier string } `json:"pbkdf2"`
		Argon2id struct{ Kek, Verifier string } `json:"argon2id"`
	} `json:"vault_v2"`
}

func loadVector(t *testing.T) kdfVector {
	t.Helper()
	data, err := os.ReadFile("testdata/kdf_sha512_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v kdfVector
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSha512Vector(t *testing.T) {
	v := loadVector(t)
	raw, err := ParseRecoverySecretKey(v.Zk.SecretKeyFormatted)
	if err != nil {
		t.Fatal(err)
	}
	if got := base64.StdEncoding.EncodeToString(raw); got != v.Zk.SecretKeyRaw {
		t.Fatalf("Secret Key raw = %s, want %s", got, v.Zk.SecretKeyRaw)
	}
	if _, err := ParseRecoverySecretKey("B" + v.Zk.SecretKeyFormatted[1:]); err == nil {
		t.Error("a typo passed the checksum")
	}
	cases := []struct {
		name              string
		params            KdfParams
		kek, wantVerifier string
	}{
		{"pbkdf2", KdfParams{Algorithm: "pbkdf2", Salt: v.Zk.Pbkdf2.Salt, Iterations: v.Zk.Pbkdf2.Iterations}, v.Zk.Pbkdf2.Kek, v.Zk.Pbkdf2.Verifier},
		{"argon2id", KdfParams{Algorithm: "argon2id", Salt: v.Zk.Argon2id.Salt, Ops: v.Zk.Argon2id.OpsLimit, MemoryKiB: v.Zk.Argon2id.MemLimitKib}, v.Zk.Argon2id.Kek, v.Zk.Argon2id.Verifier},
	}
	// The Vault (UNLOCK_METHODS_PLAN.md 2a): same inputs, Vault labels.
	vaultCases := []struct{ kek, verifier string }{
		{v.VaultV2.Pbkdf2.Kek, v.VaultV2.Pbkdf2.Verifier},
		{v.VaultV2.Argon2id.Kek, v.VaultV2.Argon2id.Verifier},
	}
	for i, c := range cases {
		t.Run("vault-"+c.name, func(t *testing.T) {
			kek, err := DeriveVaultKek(v.Zk.Passphrase, raw, c.params)
			if err != nil {
				t.Fatal(err)
			}
			if got := base64.StdEncoding.EncodeToString(kek); got != vaultCases[i].kek {
				t.Errorf("Vault KEK = %s, want %s", got, vaultCases[i].kek)
			}
			verifier, err := DeriveVaultVerifierHash(v.Zk.Passphrase, raw, c.params)
			if err != nil {
				t.Fatal(err)
			}
			if verifier != vaultCases[i].verifier {
				t.Errorf("Vault verifier = %s, want %s", verifier, vaultCases[i].verifier)
			}
		})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kek, err := DeriveKek(v.Zk.Passphrase, raw, c.params)
			if err != nil {
				t.Fatal(err)
			}
			if got := base64.StdEncoding.EncodeToString(kek); got != c.kek {
				t.Errorf("KEK = %s, want %s", got, c.kek)
			}
			verifier, err := DeriveVerifierHash(v.Zk.Passphrase, raw, c.params)
			if err != nil {
				t.Fatal(err)
			}
			if verifier != c.wantVerifier {
				t.Errorf("verifier = %s, want %s", verifier, c.wantVerifier)
			}
		})
	}
}

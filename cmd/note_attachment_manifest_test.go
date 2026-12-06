package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestParseManifest(t *testing.T) {
	good := `{"v":1,"files":{"a1":"` + hex.EncodeToString(make([]byte, 32)) + `"}}`
	if _, err := parseManifest(good); err != nil {
		t.Fatalf("good manifest refused: %v", err)
	}
	for _, bad := range []string{`{}`, `{"v":2,"files":{}}`, `{"v":1}`, `{"v":1,"files":{"a1":"nothex"}}`, `not json`} {
		if _, err := parseManifest(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestVerifyFile(t *testing.T) {
	file := []byte("contract v2")
	sum := sha256.Sum256(file)
	m := attachmentManifest{V: 1, Files: map[string]string{"a1": hex.EncodeToString(sum[:])}}
	if err := verifyFile(m, "a1", file); err != nil {
		t.Fatalf("matching file refused: %v", err)
	}
	if err := verifyFile(m, "a1", []byte("contract v1")); err == nil {
		t.Fatal("swapped file accepted")
	}
	// Not listed: let through (with a warning), like the web app.
	if err := verifyFile(m, "a2", file); err != nil {
		t.Fatalf("unlisted file refused: %v", err)
	}
}

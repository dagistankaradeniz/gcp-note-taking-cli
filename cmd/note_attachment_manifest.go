package cmd

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/notecrypto"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/zkcrypto"
)

// An encrypted note's attachment manifest (workspace
// CANVAS_IMAGE_ATTACHMENTS_PLAN.md, "note attachment integrity"): the
// sha512 of each plain file, sealed with the note's own key by the app
// that uploaded it, so a server that swaps in another of the account's
// files is caught. The web's lib/attachmentManifest.ts.
type attachmentManifest struct {
	V     int               `json:"v"`
	Files map[string]string `json:"files"`
}

var sha512HexPattern = regexp.MustCompile(`^[0-9a-f]{128}$`)

var errManifestUnreadable = fmt.Errorf("this note's list of files can't be checked, so its files won't be saved")

// parseManifest checks a decrypted manifest's shape.
func parseManifest(plain string) (attachmentManifest, error) {
	var m attachmentManifest
	if json.Unmarshal([]byte(plain), &m) != nil || m.V != 2 || m.Files == nil {
		return m, errManifestUnreadable
	}
	for _, h := range m.Files {
		if !sha512HexPattern.MatchString(h) {
			return m, errManifestUnreadable
		}
	}
	return m, nil
}

// verifyFile refuses a file whose hash isn't the one the manifest records;
// a file the manifest doesn't list is let through with a warning.
func verifyFile(m attachmentManifest, attachmentID string, plain []byte) error {
	want, ok := m.Files[attachmentID]
	if !ok {
		ui.Notice(os.Stderr, "Warning: this file isn't in the note's list of files.")
		return nil
	}
	sum := sha512.Sum512(plain)
	if hex.EncodeToString(sum[:]) != want {
		return fmt.Errorf("this file doesn't match the note, so it wasn't saved")
	}
	return nil
}

// checkAgainstManifest opens the note's manifest the way it was sealed: a
// locked or Vault note's with the note's key, a Zero-Knowledge note's with
// the account key under the note's own binding id (its title is opened
// first, with the same opener, which refuses an envelope from any other
// item). A note with no manifest yet is not checked.
func checkAgainstManifest(c *client.Client, noteID string, list client.AttachmentListResponse, attachmentID string, plain, dek, lockKey []byte) error {
	if list.Manifest == nil {
		return nil
	}
	var note client.Note
	if err := c.Do("GET", "/v1/notes/"+url.PathEscape(noteID), nil, nil, &note); err != nil {
		return err
	}
	var opened string
	switch {
	case note.NoteEncrypted || note.VaultEncrypted:
		if lockKey == nil {
			key, err := noteLockKey(c, note)
			if err != nil {
				return err
			}
			lockKey = key
		}
		text, err := notecrypto.DecryptString(lockKey, *list.Manifest)
		if err != nil {
			return errManifestUnreadable
		}
		opened = text
	case dek != nil:
		opener := zkcrypto.NewOpener(dek, "note")
		if _, err := opener.String("title", note.Title); err != nil {
			return errManifestUnreadable
		}
		text, err := opener.String("attachment_manifest", *list.Manifest)
		if err != nil {
			return errManifestUnreadable
		}
		opened = text
	default:
		// A plain note keeps no manifest; one here wasn't written by the app.
		return nil
	}
	m, err := parseManifest(opened)
	if err != nil {
		return err
	}
	return verifyFile(m, attachmentID, plain)
}

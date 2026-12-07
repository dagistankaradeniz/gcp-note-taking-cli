package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/auth"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/workspace"
	"github.com/zalando/go-keyring"
)

// Removing a workspace signs it out: its token is revoked on that
// workspace's own server before the local copy is forgotten.
func TestWorkspaceRemoveRevokesItsToken(t *testing.T) {
	keyring.MockInit()
	t.Setenv("HOME", t.TempDir())
	forceFlag = true
	t.Cleanup(func() { forceFlag = false })

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.URL.Path + " " + r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	reg, err := workspace.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg.Workspaces["work"] = workspace.Workspace{Name: "work", APIBase: srv.URL}
	if err := reg.Save(); err != nil {
		t.Fatal(err)
	}
	if err := auth.NewStoreFor("work").Save("tok"); err != nil {
		t.Fatal(err)
	}

	if err := workspaceRemoveCmd.RunE(workspaceRemoveCmd, []string{"work"}); err != nil {
		t.Fatal(err)
	}
	if got != "POST /v1/auth/revoke Bearer tok" {
		t.Errorf("revoke request = %q", got)
	}
	if token, _ := auth.NewStoreFor("work").Load(); token != "" {
		t.Error("the token is still stored")
	}
	reg, _ = workspace.Load()
	if _, known := reg.Get("work"); known {
		t.Error("the workspace is still registered")
	}
}

package client

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRequireHTTPS(t *testing.T) {
	cases := map[string]bool{
		"https://note-taking-app-prod.web.app/v1/notes": true,
		"http://localhost:8000/v1/notes":                true,
		"http://127.0.0.1:8000/v1/notes":                true,
		"http://[::1]:8000/v1/notes":                    true,
		"http://example.com/v1/notes":                   false,
		"http://localhost.evil.com/v1/notes":            false,
		"ftp://example.com/":                            false,
	}
	for raw, ok := range cases {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := requireHTTPS(u) == nil; got != ok {
			t.Errorf("requireHTTPS(%s) allowed=%v, want %v", raw, got, ok)
		}
	}
}

func TestDoRefreshesOnceAfter401(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		if r.Header.Get("Authorization") != "Bearer new" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New(srv.URL, "old")
	c.Refresh = func() (string, error) { return "new", nil }
	if err := c.Do("POST", "/v1/auth/revoke", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "Bearer old" || seen[1] != "Bearer new" {
		t.Errorf("requests = %v", seen)
	}
}

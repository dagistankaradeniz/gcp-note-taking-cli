package cmd

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSearchQuery(t *testing.T) {
	q, err := searchQuery("budget", nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got := q["kinds"]; !reflect.DeepEqual(got, searchKinds) {
		t.Errorf("default kinds = %v", got)
	}
	q, err = searchQuery("budget", []string{"task"}, 25)
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("q") != "budget" || q.Get("limit") != "25" || !reflect.DeepEqual(q["kinds"], []string{"task"}) {
		t.Errorf("query = %v", q)
	}
	for _, bad := range []struct {
		kinds []string
		limit int
	}{{nil, 0}, {nil, 26}, {[]string{"folder"}, 10}} {
		if _, err := searchQuery("x", bad.kinds, bad.limit); err == nil {
			t.Errorf("searchQuery(%v, %d) should fail", bad.kinds, bad.limit)
		}
	}
}

func TestSkippedKinds(t *testing.T) {
	got := skippedKinds([]string{"note", "task", "canvas"}, []string{"note"})
	if !reflect.DeepEqual(got, []string{"task", "canvas"}) {
		t.Errorf("skipped = %v", got)
	}
	if got := skippedKinds([]string{"note"}, []string{"note"}); got != nil {
		t.Errorf("skipped = %v", got)
	}
}

func TestRevokeToken(t *testing.T) {
	status := http.StatusNoContent
	var path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.Method+" "+r.URL.Path, r.Header.Get("Authorization")
		w.WriteHeader(status)
	}))
	defer srv.Close()
	t.Setenv("QUILLINK_API_BASE", srv.URL)

	if err := revokeToken("tok"); err != nil {
		t.Fatal(err)
	}
	if path != "POST /v1/auth/revoke" || auth != "Bearer tok" {
		t.Errorf("request = %q, %q", path, auth)
	}
	status = http.StatusUnauthorized
	if err := revokeToken("tok"); err != nil {
		t.Errorf("an already dead token should count as revoked: %v", err)
	}
	status = http.StatusInternalServerError
	if err := revokeToken("tok"); err == nil {
		t.Error("a server error should be reported")
	}
}

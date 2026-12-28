package main

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/wordpress/site"
)

func TestSQLiteInstallation(t *testing.T) {
	const home = "http://127.0.0.1:8080"
	root := filepath.Join(t.TempDir(), "site")
	secret := rand.Text() + rand.Text()
	open := func() http.Handler {
		t.Helper()
		h, err := site.Local(root, home, secret, plugin)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	h := open()
	pw := rand.Text()
	form := url.Values{"weblog_title": {"Offline Example"}, "user_name": {"author"}, "admin_password": {pw}, "admin_password2": {pw}, "admin_email": {"author@example.org"}}
	r := httptest.NewRequest("POST", home+"/wp-admin/install.php?step=2", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Success!") {
		t.Fatalf("installation failed: HTTP %d", w.Code)
	}
	h = open()
	for _, test := range []struct {
		url      string
		status   int
		contains string
	}{
		{home + "/", 200, "Offline Example"},
		{home + "/?rest_route=/wp/v2/posts", 200, "Hello world!"},
		{home + "/wp-content/database/test.css", 404, ""},
		{"http://example.org/", 404, ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", test.url, nil))
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.contains) {
			t.Errorf("%s: unexpected response (HTTP %d)", test.url, w.Code)
		}
	}
}

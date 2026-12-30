package main

import (
	"crypto/rand"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteInstallation(t *testing.T) {
	const home = "http://127.0.0.1:8080"
	root := filepath.Join(t.TempDir(), "site")
	secret := rand.Text() + rand.Text()
	prepare := func() {
		t.Helper()
		if out, err := exec.Command("sh", "prepare.sh", root).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	prepare()
	h := wordpress(root, "127.0.0.1:8080", secret)
	pw := rand.Text()
	form := url.Values{"weblog_title": {"Offline Example"}, "user_name": {"author"}, "admin_password": {pw}, "admin_password2": {pw}, "admin_email": {"author@example.org"}}
	r := httptest.NewRequest("POST", home+"/wp-admin/install.php?step=2", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Success!") {
		t.Fatalf("installation failed: HTTP %d", w.Code)
	}
	prepare()
	h = wordpress(root, "127.0.0.1:8080", secret)
	for _, test := range []struct {
		url      string
		status   int
		contains string
	}{
		{home + "/", 200, "Offline Example"},
		{home + "/?rest_route=/wp/v2/posts", 200, "Hello world!"},
		{home + "/wp-content/database/test.css", 404, ""},
		{home + "/wp-config.php", 404, ""},
		{home + "/wp-content/db.php", 404, ""},
		{home + "/wp-admin/../wp-config.php", 404, ""},
		{home + "/wp-includes/css/dashicons.min.css", 200, "dashicons"},
		{"http://example.org/", 404, ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", test.url, nil))
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.contains) {
			t.Errorf("%s: unexpected response (HTTP %d)", test.url, w.Code)
		}
	}
}

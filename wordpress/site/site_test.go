package site

import (
	"database/sql"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	db, err := openStore("", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for url, want := range map[string]string{"/": "WordPress 6.9.1 · PHP 8.6.1", "/?p=1": "<p>Next.js dispatches", "/?p=2": "<p>WordPress loads", "/?p=3": "<p>These posts", "/?p=4": "", "/?p=1&p=2": "", "/?p=1%3B": ""} {
		w := httptest.NewRecorder()
		render(w, httptest.NewRequest("GET", url, nil), db)
		status := 200
		if want == "" {
			status = 404
		}
		if w.Code != status || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), "<h2></h2>") || strings.Contains(w.Body.String(), "<h1></h1>") {
			t.Errorf("%s: %d %.120s", url, w.Code, w.Body.String())
		}
	}
}

func TestSQLiteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := openStore("", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(seed); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openStore("", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkChanges(t, db, "wp_posts")
}

func TestPostgres(t *testing.T) {
	url := os.Getenv("WP_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("Set WP_TEST_POSTGRES_URL to test PostgreSQL")
	}
	db, err := openStore(url, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	// A session-local table shadows any existing wp_posts table.
	if _, err = db.Exec(strings.Replace(seed, "CREATE TABLE", "CREATE TEMP TABLE", 1)); err != nil {
		t.Fatal(err)
	}
	// Pin subsequent writes to the temporary schema.
	if _, err = db.Exec("SET search_path TO pg_temp"); err != nil {
		t.Fatal(err)
	}
	checkChanges(t, db, "pg_temp.wp_posts")
}

func checkChanges(t *testing.T, db *sql.DB, table string) {
	t.Helper()
	request := func(url string, code int) string {
		w := httptest.NewRecorder()
		render(w, httptest.NewRequest("GET", url, nil), db)
		if w.Code != code {
			t.Fatalf("%s: got %d, want %d", url, w.Code, code)
		}
		return w.Body.String()
	}
	exec := func(query string) {
		if _, err := db.Exec(strings.Replace(query, "wp_posts", table, 1)); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO wp_posts (id,post_title,post_excerpt,post_content) VALUES (42,'Hidden draft','Short','<script>alert(1)</script>')")
	request("/?p=42", 404)
	if strings.Contains(request("/", 200), "Hidden draft") {
		t.Fatal("draft exposed")
	}
	exec("UPDATE wp_posts SET post_title='New entry',post_status='publish' WHERE id=42")
	if !strings.Contains(request("/", 200), "/?p=42") {
		t.Fatal("missing new link")
	}
	page := request("/?p=42", 200)
	if !strings.Contains(page, "<h1>New entry</h1>") || strings.Contains(page, "<script>") {
		t.Fatal("incorrect render")
	}
	exec("UPDATE wp_posts SET post_type='page' WHERE id=42")
	request("/?p=42", 404)
	checkPublish(t, db)
	db.Close()
	request("/", 503)
}

func checkPublish(t *testing.T, db *sql.DB) {
	t.Helper()
	const key = "integration-test-password"
	t.Setenv("WP_ADMIN_PASSWORD", key)
	send := func(method, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/wp-admin", strings.NewReader(body))
		r.SetBasicAuth("admin", key)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		render(w, r, db)
		return w
	}
	unauth := httptest.NewRecorder()
	render(unauth, httptest.NewRequest("GET", "/wp-admin", nil), db)
	if unauth.Code != 401 {
		t.Fatal(unauth.Code)
	}
	if w := send("POST", "post_title=Draft&content=Hello"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	page := send("GET", "")
	token := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(page.Body.String())
	if page.Code != 200 || len(token) != 2 || !strings.Contains(page.Body.String(), "wp-editor-area") {
		t.Fatal("missing editor or token", page.Code)
	}
	form := url.Values{"csrf": {token[1]}, "post_title": {"A writer's note"}, "content": {"Tea & coffee ✓"}}
	w := send("POST", form.Encode())
	if w.Code != 303 || w.Header().Get("Location") != "/?p=43" {
		t.Fatal(w.Code, w.Header())
	}
	post := httptest.NewRecorder()
	render(post, httptest.NewRequest("GET", w.Header().Get("Location"), nil), db)
	if post.Code != 200 || !strings.Contains(post.Body.String(), "Tea &amp; coffee ✓") {
		t.Fatal("published post missing", post.Code)
	}
	t.Setenv("WP_ADMIN_PASSWORD", "")
	if w := send("GET", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

package site

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
)

func BenchmarkApp(b *testing.B) {
	id := os.Getenv("WP_BENCH_POST")
	user := os.Getenv("WP_TEST_USER")
	if id == "" || user == "" || os.Getenv("WP_TEST_PASSWORD") == "" || os.Getenv("WP_TEST_MYSQL_DSN") == "" {
		b.Skip("requires an installed test site with a published post and an editor account")
	}
	if n, err := strconv.ParseUint(id, 10, 63); err != nil || n == 0 {
		b.Fatal("invalid WP_BENCH_POST")
	}
	b.Setenv("WP_PAGE_CACHE", "0")
	home := os.Getenv("WP_URL")
	s, err := open(os.Getenv("WP_TEST_MYSQL_DSN"), home, os.Getenv("WP_SECRET"), false)
	if err != nil {
		b.Fatal(err)
	}
	defer s.db.pool.Close()
	// Run the login flow before timing. Only the admin requests use the cookie jar.
	jar, _ := cookiejar.New(nil)
	login := url.Values{"log": {user}, "pwd": {os.Getenv("WP_TEST_PASSWORD")}, "testcookie": {"1"}, "wp-submit": {"Log In"}}
	r := httptest.NewRequest("POST", home+"/wp-login.php", strings.NewReader(login.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(&http.Cookie{Name: "wordpress_test_cookie", Value: "WP Cookie check"})
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 302 {
		b.Fatal("login", w.Code)
	}
	jar.SetCookies(r.URL, w.Result().Cookies())
	for _, route := range []struct {
		name, path, check string
		auth              bool
	}{
		{"Home", "/", "wp-content/", false},
		{"Article", "/?p=" + id, "wp-block-post-title", false},
		{"REST", "/?rest_route=/wp/v2/posts", "rendered", false},
		{"Dashboard", "/wp-admin/", "Dashboard", true},
		{"Editor", "/wp-admin/post.php?post=" + id + "&action=edit", "wp-block-editor", true},
	} {
		b.Run(route.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r := httptest.NewRequest("GET", home+route.path, nil)
				if route.auth {
					for _, c := range jar.Cookies(r.URL) {
						r.AddCookie(c)
					}
				}
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				if w.Code != 200 || !strings.Contains(w.Body.String(), route.check) {
					b.Fatalf("unexpected response from %s (HTTP %d, %d bytes)", route.path, w.Code, w.Body.Len())
				}
			}
		})
	}
}

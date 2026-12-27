package site

import (
	"io/fs"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestBundle(t *testing.T) {
	s, err := open("test@tcp(127.0.0.1:1)/wp", "http://localhost", testSecret, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.pool.Close()
	for _, file := range []string{"index.php", "wp-admin/install.php", "wp-admin/post-new.php", "wp-includes/version.php", "wp-content/themes/twentytwentyfive/style.css", "wp-content/db.php", "wp-config.php"} {
		if _, err := fs.Stat(s.files, file); err != nil {
			t.Error(err)
		}
	}
	for _, p := range []string{"/wp-config.php", "/wp-content/db.php", "/wp-includes/version.php", "/wp-admin/install.php", "/wp-admin/setup-config.php", "/wp-admin/../wp-config.php", "/wp-content/missing.css", "/readme.html"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 404 {
			t.Errorf("%s returned %d", p, w.Code)
		}
	}
	font := httptest.NewRequest("GET", "/wp-content/themes/twentytwentyfive/assets/fonts/manrope/Manrope-VariableFont_wght.woff2", nil)
	font.Header.Set("Range", "bytes=0-3")
	partial := httptest.NewRecorder()
	s.ServeHTTP(partial, font)
	if partial.Code != 206 || partial.Body.String() != "wOF2" {
		t.Fatalf("font range returned %d", partial.Code)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/wp-includes/css/dashicons.min.css?ver=1", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "dashicons") {
		t.Errorf("CSS response %d", w.Code)
	}
}

func TestInstallOrigin(t *testing.T) {
	for _, u := range []string{"https://example.org", "http://example.org", "http://localhost/path", "http://localhost#fragment"} {
		if _, err := open("test@tcp(localhost)/wp", u, testSecret, true); err == nil {
			t.Errorf("allowed installer on %s", u)
		}
	}
}

func BenchmarkWordPress(b *testing.B) {
	dsn := os.Getenv("WP_TEST_MYSQL_DSN")
	if dsn == "" {
		b.Skip("set WP_TEST_MYSQL_DSN for an installed test site")
	}
	s, err := open(dsn, os.Getenv("WP_URL"), os.Getenv("WP_SECRET"), false)
	if err != nil {
		b.Fatal(err)
	}
	defer s.db.pool.Close()
	if _, err := s.image(); err != nil {
		b.Fatal(err)
	}
	for label, p := range map[string]string{"Home": "/", "Login": "/wp-login.php", "Posts": "/?rest_route=/wp/v2/posts", "Stylesheet": "/wp-includes/css/dashicons.min.css"} {
		b.Run(label, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.ServeHTTP(w, httptest.NewRequest("GET", s.home.String()+p, nil))
				if w.Code != 200 || w.Body.Len() == 0 {
					b.Fatalf("%s returned %d", p, w.Code)
				}
			}
		})
	}
}

package site

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// BenchmarkSite runs the whole request handler, including SQLite, PHP and HTML.
func BenchmarkSite(b *testing.B) {
	const password = "local-benchmark-only"
	b.Setenv("WP_ADMIN_PASSWORD", password)
	for _, tc := range []struct {
		name, path, want string
		status           int
	}{
		{"Index", "/", "/?p=1", 200},
		{"Article", "/?p=1", "<p>Next.js dispatches", 200},
		{"Missing", "/?p=99999", "", 404},
		{"Editor", "/wp-admin", "wp-editor-area", 200},
		{"Publish", "/wp-admin", "", 303},
	} {
		b.Run(tc.name, func(b *testing.B) {
			db, err := openStore("", "")
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			method, body := "GET", ""
			if tc.status == 303 {
				method = "POST"
				body = url.Values{"post_title": {"Benchmark article"}, "content": {"A measured post."}, "csrf": {token(password, time.Now().Unix()/3600)}}.Encode()
			}
			once := func() {
				r := httptest.NewRequest(method, tc.path, strings.NewReader(body))
				if tc.path == "/wp-admin" {
					r.SetBasicAuth("admin", password)
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				}
				w := httptest.NewRecorder()
				render(w, r, db)
				if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
					b.Fatalf("%d %.120s", w.Code, w.Body.String())
				}
			}
			once()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				once()
			}
			b.StopTimer()
			if tc.status == 303 {
				var n int
				if err := db.QueryRow("SELECT COUNT(*) FROM wp_posts WHERE post_title='Benchmark article' AND post_content='A measured post.' AND post_status='publish'").Scan(&n); err != nil || n != b.N+1 {
					b.Fatal(n, err)
				}
			}
		})
	}
}

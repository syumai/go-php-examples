package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func TestLaravel(t *testing.T) {
	cfg := php.Config{Root: "."}
	handler := phphttp.Handler(cfg, "public/index.php")
	for _, tc := range []struct {
		name, method, url, body string
		status                  int
		want, exclude           string
	}{
		{"Blade", "GET", "/", "", 200, "Tokyo on foot", "@forelse"},
		{"Filter", "GET", "/?minutes=40", "", 200, "Yanaka", "Sumida"},
		{"Empty", "GET", "/?minutes=5", "", 200, "No walks", "Yanaka"},
		{"Walk link", "GET", "/", "", 200, `href="/walks/kanda"`, "/api/"},
		{"Walk", "GET", "/walks/kanda", "", 200, `href="/plan?walk=kanda"`, ""},
		{"Planner", "GET", "/plan?walk=kanda", "", 200, `value="kanda" selected`, ""},
		{"Schedule", "GET", "/itinerary?walk=kanda&start=09%3A00&pause=15", "", 200, "<time>10:05</time>", ""},
		{"Midnight", "GET", "/itinerary?walk=kanda&start=23%3A35&pause=30", "", 200, "00:55 +1 day", ""},
		{"No break", "GET", "/itinerary?walk=yanaka&start=11%3A00&pause=0", "", 200, "<time>11:35</time>", "break here"},
		{"Edit", "GET", "/plan?walk=sumida&start=18%3A15&pause=30", "", 200, `value="30" selected`, ""},
		{"Invalid time", "GET", "/itinerary?walk=kanda&start=49%3A90&pause=0", "", 422, `role="alert"`, ""},
		{"Invalid walk", "GET", "/itinerary?walk=unknown&start=09%3A00&pause=0", "", 422, `role="alert"`, ""},
		{"Invalid break", "GET", "/itinerary?walk=kanda&start=09%3A00&pause=10", "", 422, `role="alert"`, ""},
		{"Missing page", "GET", "/walks/missing", "", 404, "Page not found", ""},
		{"Detail", "GET", "/api/walks/kanda", "", 200, `"minutes":50`, ""},
		{"Missing", "GET", "/api/walks/missing", "", 404, "Walk not found", ""},
		{"Plan", "POST", "/api/plan", "minutes=60", 200, `"walks":["yanaka","kanda"]`, "sumida"},
		{"JSON", "POST", "/api/plan", `{"minutes":60}`, 200, `"walks":["yanaka","kanda"]`, "sumida"},
		{"Invalid", "POST", "/api/plan", "minutes=500", 422, `"errors":`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://127.0.0.1:8080"+tc.url, strings.NewReader(tc.body))
			if tc.name == "JSON" {
				r.Header.Set("Content-Type", "application/json")
			} else if tc.method == "POST" {
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			body := w.Body.String()
			if w.Code != tc.status || !strings.Contains(body, tc.want) || (tc.exclude != "" && strings.Contains(body, tc.exclude)) {
				t.Fatalf("HTTP %d: %.500s", w.Code, body)
			}
			if !strings.HasPrefix(tc.url, "/api/") && !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
				t.Fatalf("Expected HTML: %v", w.Header())
			}
			if strings.HasPrefix(tc.url, "/api/") && (!json.Valid(w.Body.Bytes()) || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")) {
				t.Fatalf("Expected JSON: %v %.200s", w.Header(), body)
			}
		})
	}
}

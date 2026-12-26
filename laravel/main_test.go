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
	ctx := t.Context()
	rt, err := php.NewWithConfig(ctx, php.Config{Root: "."})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	handler := phphttp.Handler(rt, "public/index.php")
	for _, tc := range []struct {
		name, method, url, body string
		status                  int
		want, exclude           string
	}{
		{"Blade", "GET", "/", "", 200, "Tokyo on foot", "@forelse"},
		{"Filter", "GET", "/?minutes=40", "", 200, "Yanaka", "Sumida"},
		{"Empty", "GET", "/?minutes=5", "", 200, "No walks", "Yanaka"},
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
			if strings.HasPrefix(tc.url, "/api/") && (!json.Valid(w.Body.Bytes()) || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")) {
				t.Fatalf("Expected JSON: %v %.200s", w.Header(), body)
			}
		})
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApp(t *testing.T) {
	w := request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "2026-12-28T09:00:00+09:00") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = request(handler(), "GET", "/?schedule=bad", "", "")
	if w.Code != 422 || !strings.Contains(w.Body.String(), "Invalid cron") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

// request runs the PHP front controller without opening a network port.
func request(h http.Handler, method, target, contentType, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://localhost"+target, strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

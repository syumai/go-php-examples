package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApp(t *testing.T) {
	w := request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Sumida River") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = request(handler(), "GET", "/bay", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "100 minutes") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = request(handler(), "GET", "/unknown", "", "")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "Unknown ride") {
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

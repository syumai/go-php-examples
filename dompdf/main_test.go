package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuide(t *testing.T) {
	w := request(handler(), "GET", "/", "", "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("unexpected response %d %v", w.Code, w.Header())
	}
	body := w.Body.String()
	for _, marker := range []string{"%PDF-", "/Type /Page\n", "/Count 1", "%%EOF"} {
		if !strings.Contains(body, marker) {
			t.Errorf("missing %q", marker)
		}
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

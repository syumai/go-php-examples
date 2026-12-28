package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApp(t *testing.T) {
	w := request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<strong>river</strong>") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = request(handler(), "POST", "/", "application/x-www-form-urlencoded", "source=%2Asafe%2A%3Cscript%3Ebad%3C%2Fscript%3E")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<em>safe</em>") || strings.Contains(w.Body.String(), "<script>") {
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

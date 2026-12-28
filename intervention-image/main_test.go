package main

import (
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChart(t *testing.T) {
	w := request(handler(), "GET", "/", "", "")
	img, err := png.Decode(w.Body)
	if err != nil || img.Bounds().Dx() != 720 || img.Bounds().Dy() != 210 || img.At(360, 30) == img.At(360, 90) {
		t.Fatalf("Invalid chart: %v", err)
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

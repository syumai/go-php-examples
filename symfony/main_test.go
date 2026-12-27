package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestApp(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Sumida River") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "GET", "/bay", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "100 minutes") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "GET", "/unknown", "", "")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "Unknown ride") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

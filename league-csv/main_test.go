package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestApp(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "\"River\": 20") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "\"Tokyo, Bay\": 24") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

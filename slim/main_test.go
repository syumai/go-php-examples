package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestApp(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Yoyogi Park") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "POST", "/plan", "application/json", "{\"minutes\":30}")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Yoyogi Park") || strings.Contains(w.Body.String(), "Sumida River") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "POST", "/plan", "application/json", "{\"minutes\":-1}")
	if w.Code != 422 || !strings.Contains(w.Body.String(), "positive integer") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

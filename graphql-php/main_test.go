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
	w = server.Request(handler(), "POST", "/", "application/json", "{\"query\": \"query Find($key: ID!) { ride(id: $key) { name } }\", \"variables\": {\"key\": \"bay\"}}")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Tokyo Bay") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "POST", "/", "application/json", "{}")
	if w.Code != 400 || !strings.Contains(w.Body.String(), "Expected") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

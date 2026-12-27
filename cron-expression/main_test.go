package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestApp(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "2026-12-28T09:00:00+09:00") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "GET", "/?schedule=bad", "", "")
	if w.Code != 422 || !strings.Contains(w.Body.String(), "Invalid cron") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

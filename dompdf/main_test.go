package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestGuide(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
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

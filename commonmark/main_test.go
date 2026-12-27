package main

import (
	"strings"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestApp(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<strong>river</strong>") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
	w = server.Request(handler(), "POST", "/", "application/x-www-form-urlencoded", "source=%2Asafe%2A%3Cscript%3Ebad%3C%2Fscript%3E")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<em>safe</em>") || strings.Contains(w.Body.String(), "<script>") {
		t.Fatalf("HTTP %d %.300s", w.Code, w.Body.String())
	}
}

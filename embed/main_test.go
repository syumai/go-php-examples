package main

import (
	"bytes"
	"testing"
)

func TestReceipt(t *testing.T) {
	var b bytes.Buffer
	if err := run(t.Context(), &b, []string{"coffee", "tea"}); err != nil || b.String() != "coffee  450 JPY\ntea  320 JPY\nTotal  770 JPY\n" {
		t.Fatalf("%v %q", err, b.String())
	}
	if err := run(t.Context(), &b, []string{"unknown"}); err == nil {
		t.Fatal("expected lookup failure")
	}
}

package main

import (
	"image/png"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestChart(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	img, err := png.Decode(w.Body)
	if err != nil || img.Bounds().Dx() != 720 || img.Bounds().Dy() != 210 || img.At(360, 30) == img.At(360, 90) {
		t.Fatalf("Invalid chart: %v", err)
	}
}

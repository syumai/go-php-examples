package main

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"

	"github.com/syumai/go-php-examples/internal/server"
)

func TestWorkbook(t *testing.T) {
	w := server.Request(handler(), "GET", "/", "", "")
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatalf("%v HTTP %d %.200s", err, w.Code, w.Body.String())
	}
	sheet, err := z.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer sheet.Close()
	data, err := io.ReadAll(sheet)
	if err != nil || !bytes.Contains(data, []byte("SUM(D2:D3)")) || !bytes.Contains(data, []byte("<v>4800</v>")) {
		t.Fatalf("Missing budget total: %v %.200s", err, data)
	}
}

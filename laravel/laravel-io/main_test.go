package main

import (
	"encoding/base64"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
)

// Reference values from PHP CLI openssl_encrypt with AES-256-CBC and options 0.
func TestCookieEncryption(t *testing.T) {
	encode := func(s string) php.Value { return php.ValueOf(base64.StdEncoding.EncodeToString([]byte(s))) }
	for input, want := range map[string]string{
		"":                 "Mqf9+cdJ6WtprAK1Kzl6HQ==",
		"cookie":           "YSIgT/lPmtmCtl7bnSjCnQ==",
		"0123456789abcdef": "sj0zr7uWKtRfu3PLsM0QAXb9wMw99iy9UlPq2u4fSm8=",
	} {
		result, err := encryptCookie(t.Context(), []php.Value{encode(input), encode(strings.Repeat("K", 32)), encode(strings.Repeat("I", 16))})
		if err != nil {
			t.Fatal(err)
		}
		got, err := php.As[string](result)
		if err != nil || got != want {
			t.Fatalf("input %q: got %q, %v, want %q", input, got, err, want)
		}
	}
}

// Run selected Laravel.io tests in go-php.
package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"log"
	"os"

	php "github.com/syumai/go-php"
)

// Laravel encrypts session cookies when sending redirects. Only support
// the AES-256-CBC encryption call used by this app's test configuration.
const bootstrap = `
function openssl_cipher_iv_length($cipher) {
 if ($cipher !== 'aes-256-cbc') throw new LogicException('Unsupported cipher');
 return 16;
}
function openssl_encrypt($data, $cipher, $key, $options, $iv, &$tag) {
 if ($cipher !== 'aes-256-cbc' || $options !== 0) throw new LogicException('Unsupported encryption options');
 $tag = null;
 return encryptCookie(base64_encode($data),base64_encode($key),base64_encode($iv));
}
`

func encryptCookie(_ context.Context, args []php.Value) (php.Value, error) {
	if len(args) != 3 {
		return php.Value{}, errors.New("expected data, key and IV")
	}
	var decoded [3][]byte
	for i, v := range args {
		s, err := php.As[string](v)
		if err != nil {
			return php.Value{}, err
		}
		decoded[i], err = base64.StdEncoding.DecodeString(s)
		if err != nil {
			return php.Value{}, err
		}
	}
	data, key, iv := decoded[0], decoded[1], decoded[2]
	if len(key) != 32 || len(iv) != aes.BlockSize {
		return php.Value{}, errors.New("invalid key or IV size")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return php.Value{}, err
	}
	pad := aes.BlockSize - len(data)%aes.BlockSize
	data = append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(data, data)
	return php.ValueOf(base64.StdEncoding.EncodeToString(data)), nil
}

func run() error {
	ctx := context.Background()
	p, err := php.New(php.Config{
		Root:  os.Args[1],
		Env:   []string{"GPHP_CLI=1", "PHP_PATH=/gphp", "TMPDIR=/tmp"},
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	})
	if err != nil {
		return err
	}
	defer p.Close()
	if err = p.Bind("encryptCookie", encryptCookie); err != nil {
		return err
	}
	res, err := p.Eval(ctx, bootstrap)
	if err != nil {
		return err
	}
	if res.Error != nil {
		return res.Error
	}
	return p.RunFile(ctx, "vendor/bin/pest", os.Args[2:])
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: laravel-io ROOT PEST_ARGS...")
	}
	if err := run(); err != nil {
		if code, ok := php.ExitCode(err); ok {
			os.Exit(code)
		}
		log.Fatal(err)
	}
}

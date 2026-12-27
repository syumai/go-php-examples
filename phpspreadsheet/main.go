package main

import (
	"net/http"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php-examples/internal/server"
	"github.com/syumai/go-php/phphttp"
)

func handler() http.Handler {
	return phphttp.Handler(php.Config{Root: "."}, "public/index.php")
}

func main() {
	server.Listen(handler())
}

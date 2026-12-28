package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func handler() http.Handler {
	return phphttp.Handler(php.Config{Root: "."}, "public/index.php")
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	if _, err := os.Stat("vendor/autoload.php"); err != nil {
		log.Fatal("Run gphp mod download --locked --no-dev --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-iconv --ignore-platform-req=ext-zip to install PHP dependencies.")
	}
	s := http.Server{Addr: *addr, Handler: handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("Open http://%s/", *addr)
	log.Fatal(s.ListenAndServe())
}

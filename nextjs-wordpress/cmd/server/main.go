package main

import (
	"github.com/syumai/go-php-examples/nextjs-wordpress/site"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("WP_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	s := http.Server{Addr: addr, Handler: http.HandlerFunc(site.Handle), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}

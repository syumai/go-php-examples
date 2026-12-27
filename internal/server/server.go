// Package server shares the local HTTP listener between examples.
package server

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"
)

func Listen(h http.Handler) {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	if _, err := os.Stat("vendor/autoload.php"); err != nil {
		log.Fatal("Run composer install in this example first.")
	}
	s := http.Server{Addr: *addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("Open http://%s/", *addr)
	log.Fatal(s.ListenAndServe())
}

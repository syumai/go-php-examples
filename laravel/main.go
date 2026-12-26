// Command laravel mounts a Laravel front controller on Go's HTTP server.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	if _, err := os.Stat("vendor/autoload.php"); err != nil {
		log.Fatal("Run composer install in the laravel directory first.")
	}
	ctx := context.Background()
	rt, err := php.NewWithConfig(ctx, php.Config{Root: "."})
	if err != nil {
		log.Fatal(err)
	}
	defer rt.Close(ctx)
	server := http.Server{
		Addr:              *addr,
		Handler:           phphttp.Handler(rt, "public/index.php"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
	}
	log.Printf("Tokyo on foot: http://%s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

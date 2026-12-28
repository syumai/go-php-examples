// Run a local WordPress site without MySQL or Node.js.
package main

import (
	"crypto/rand"
	_ "embed"
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/syumai/go-php-examples/wordpress/site"
)

//go:embed sqlite-plugin.zip
var plugin []byte

func main() {
	port := flag.Int("port", 8080, "local HTTP port")
	flag.Parse()
	addr := "127.0.0.1:" + strconv.Itoa(*port)
	if err := os.MkdirAll(".local", 0700); err != nil {
		log.Fatal(err)
	}
	secret, err := os.ReadFile(".local/secret")
	if os.IsNotExist(err) {
		secret = []byte(rand.Text() + rand.Text())
		err = os.WriteFile(".local/secret", secret, 0600)
	}
	if err != nil {
		log.Fatal(err)
	}
	h, err := site.Local(".local/site", "http://"+addr, string(secret), plugin)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Open http://" + addr + "/wp-admin/install.php")
	s := http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}

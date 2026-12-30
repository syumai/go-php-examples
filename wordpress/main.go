// Serve a local WordPress installation with go-php and SQLite.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func main() {
	port := flag.Int("port", 8080, "local HTTP port")
	flag.Parse()
	addr := "127.0.0.1:" + strconv.Itoa(*port)
	if _, err := os.Stat("public/wp-config.php"); err != nil {
		log.Fatal("run make prepare first: ", err)
	}
	secret, err := os.ReadFile(".secret")
	if errors.Is(err, os.ErrNotExist) {
		secret = []byte(rand.Text() + rand.Text())
		err = os.WriteFile(".secret", secret, 0600)
	}
	if err != nil {
		log.Fatal(err)
	}
	if len(secret) < 32 {
		log.Fatal("invalid .secret")
	}
	log.Println("Open http://" + addr + "/wp-admin/install.php")
	server := http.Server{Addr: addr, Handler: wordpress("public", addr, string(secret)), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func wordpress(root, addr, secret string) http.Handler {
	cfg := php.Config{Root: root, Env: []string{"WP_URL=http://" + addr, "WP_SECRET=" + secret}}
	opts := phphttp.Options{DocumentRoot: ".", Timeout: 2 * time.Minute}
	files := os.DirFS(root)
	var requests sync.Mutex // Serialize writes to the local SQLite database.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if r.Host != addr || strings.Contains(name, "\\") || strings.HasPrefix(strings.ToLower(name), "wp-content/database/") {
			http.NotFound(w, r)
			return
		}
		if name != "" && !fs.ValidPath(strings.TrimSuffix(name, "/")) {
			http.NotFound(w, r)
			return
		}
		switch name {
		case "wp-admin":
			http.Redirect(w, r, "/wp-admin/", http.StatusFound)
			return
		case "wp-admin/", "":
			name += "index.php"
		}
		switch strings.ToLower(path.Ext(name)) {
		case ".css", ".js", ".jpg", ".jpeg", ".gif", ".png", ".svg", ".webp", ".ico", ".woff", ".woff2", ".ttf", ".eot", ".avif":
			if strings.HasPrefix(name, "wp-includes/") || strings.HasPrefix(name, "wp-content/") || strings.HasPrefix(name, "wp-admin/") {
				http.ServeFileFS(w, r, files, name)
				return
			}
			http.NotFound(w, r)
			return
		case "":
			name = "index.php"
		case ".php":
			if !entry(name) {
				http.NotFound(w, r)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		if info, err := fs.Stat(files, name); err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		requests.Lock()
		defer requests.Unlock()
		opts.Handler(cfg, name).ServeHTTP(w, r)
	})
}

func entry(name string) bool {
	switch name {
	case "index.php", "wp-login.php", "wp-comments-post.php", "wp-signup.php", "wp-activate.php":
		return true
	case "wp-admin/setup-config.php", "wp-admin/upgrade.php":
		return false
	}
	return path.Dir(name) == "wp-admin" && path.Ext(name) == ".php"
}

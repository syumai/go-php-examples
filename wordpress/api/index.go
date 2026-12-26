// Package handler forwards Vercel requests to the same Go routes as Next.js.
package handler

import (
	"net/http"

	route "github.com/syumai/go-php-examples/wordpress/app"
	admin "github.com/syumai/go-php-examples/wordpress/app/wp-admin"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/wp-admin" || r.URL.Query().Get("admin") == "1" {
		if r.Method == "POST" {
			admin.POST(w, r)
			return
		}
		admin.GET(w, r)
		return
	}
	route.GET(w, r)
}

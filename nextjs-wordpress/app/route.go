// Package route mounts WordPress at the Next.js origin.
package route

import (
	"net/http"

	"github.com/syumai/go-php-examples/nextjs-wordpress/site"
)

func GET(w http.ResponseWriter, r *http.Request)     { site.Handle(w, r) }
func POST(w http.ResponseWriter, r *http.Request)    { site.Handle(w, r) }
func PUT(w http.ResponseWriter, r *http.Request)     { site.Handle(w, r) }
func PATCH(w http.ResponseWriter, r *http.Request)   { site.Handle(w, r) }
func DELETE(w http.ResponseWriter, r *http.Request)  { site.Handle(w, r) }
func OPTIONS(w http.ResponseWriter, r *http.Request) { site.Handle(w, r) }

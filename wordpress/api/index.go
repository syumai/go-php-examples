// Package handler serves the same WordPress tree on Vercel.
package handler

import (
	"net/http"

	"github.com/syumai/go-php-examples/wordpress/site"
)

func Handler(w http.ResponseWriter, r *http.Request) { site.Handle(w, r) }

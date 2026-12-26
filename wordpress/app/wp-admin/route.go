package route

import (
	"net/http"

	"github.com/syumai/go-php-examples/wordpress/site"
)

func GET(w http.ResponseWriter, r *http.Request)  { site.Handle(w, r) }
func POST(w http.ResponseWriter, r *http.Request) { site.Handle(w, r) }

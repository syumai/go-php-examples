package route

import (
	"github.com/syumai/go-php-examples/wordpress/site"
	"net/http"
)

func GET(w http.ResponseWriter, r *http.Request) { site.Handle(w, r) }

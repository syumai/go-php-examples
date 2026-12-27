package site

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Every instance checks the same revision before using local bytes. A render
// keeps its starting revision so a concurrent edit cannot revive an old page.
type pageCache struct {
	mu    sync.Mutex
	pages map[string]page
}

type page struct {
	revision string
	expires  time.Time
	header   http.Header
	body     []byte
}

func publicKey(r *http.Request) string {
	if r.Method != "GET" || r.URL.Path != "/" || r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		return ""
	}
	for _, name := range []string{"Cookie", "Authorization", "Origin", "X-WP-Nonce", "X-HTTP-Method-Override", "Range", "If-None-Match", "If-Modified-Since", "Cache-Control", "Pragma"} {
		if len(r.Header.Values(name)) != 0 {
			return ""
		}
	}
	q := r.URL.RawQuery
	switch q {
	case "":
		return "/"
	case "rest_route=/wp/v2/posts", "rest_route=%2Fwp%2Fv2%2Fposts":
		return "/?" + q
	}
	if id, err := strconv.ParseUint(strings.TrimPrefix(q, "p="), 10, 63); err == nil && id > 0 && q == "p="+strconv.FormatUint(id, 10) {
		return "/?" + q
	}
	return ""
}

func (c *pageCache) get(key, revision string) (page, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.pages[key]
	return p, ok && p.revision == revision && time.Now().Before(p.expires)
}

func (c *pageCache) put(key string, p page) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pages) >= 32 || c.pages == nil {
		c.pages = make(map[string]page)
	}
	c.pages[key] = p
}

func revision(ctx context.Context, conn *sql.DB) (string, error) {
	var v string
	err := conn.QueryRowContext(ctx, "SELECT COALESCE((SELECT option_value FROM wp_options WHERE option_name='_go_php_revision'),'0')").Scan(&v)
	return v, err
}

func invalidate(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "INSERT INTO wp_options (option_name,option_value,autoload) VALUES ('_go_php_revision','1','no') ON DUPLICATE KEY UPDATE option_value=CAST(option_value AS UNSIGNED)+1")
	return err
}

type response struct {
	header http.Header
	status int
	bytes.Buffer
}

func (r *response) Header() http.Header  { return r.header }
func (r *response) WriteHeader(code int) { r.status = code }

func (r *response) cacheable() bool {
	typ := r.header.Get("Content-Type")
	if r.status != 200 || r.Len() == 0 || r.Len() > 512<<10 || !(strings.HasPrefix(typ, "text/html") || strings.HasPrefix(typ, "application/json")) {
		return false
	}
	// WordPress REST replies vary by Origin. publicKey rejects every
	// request carrying Origin, so this cache holds only the absent variant.
	for _, vary := range r.header.Values("Vary") {
		if !strings.EqualFold(strings.TrimSpace(vary), "Origin") {
			return false
		}
	}
	for _, name := range []string{"Set-Cookie", "Cache-Control", "Expires", "Location", "X-WP-Nonce", "Access-Control-Allow-Origin"} {
		if len(r.header.Values(name)) > 0 {
			return false
		}
	}
	return true
}

type metrics struct {
	start   time.Time
	db      time.Duration
	queries int
	dirty   bool
}

func (m *metrics) send(w http.ResponseWriter, status int, h http.Header, body []byte, state string) {
	for k, v := range h {
		w.Header()[k] = v
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Server-Timing", fmt.Sprintf("app;dur=%.1f, db;dur=%.1f;desc=\"%d queries\", page;desc=\"%s\"", time.Since(m.start).Seconds()*1000, m.db.Seconds()*1000, m.queries, state))
	w.WriteHeader(status)
	w.Write(body)
}

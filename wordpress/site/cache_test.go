package site

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublicKey(t *testing.T) {
	for _, path := range []string{"/", "/?p=7", "/?rest_route=/wp/v2/posts"} {
		if key := publicKey(httptest.NewRequest("GET", path, nil)); key != path {
			t.Errorf("key for %s = %q", path, key)
		}
	}
	for _, path := range []string{"/wp-admin/", "/wp-login.php", "/?preview=true", "/?p=2&p=3", "/?p=2&preview=true", "/?rest_route=/wp/v2/posts&context=edit", "/?rest_route=/wp/v2/users/me", "/?p=0"} {
		if key := publicKey(httptest.NewRequest("GET", path, nil)); key != "" {
			t.Errorf("unexpected key %s", key)
		}
	}
	for _, h := range []string{"Cookie", "Authorization", "Origin", "X-WP-Nonce", "Cache-Control", "Range", "X-HTTP-Method-Override"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set(h, "test")
		if publicKey(r) != "" {
			t.Errorf("cache allowed with %s", h)
		}
	}
	if publicKey(httptest.NewRequest("POST", "/", nil)) != "" {
		t.Fatal("POST must bypass cache")
	}
}

func TestCachePrivacy(t *testing.T) {
	r := response{header: make(http.Header), status: 200}
	r.header.Set("Content-Type", "text/html; charset=utf-8")
	r.WriteString("hello")
	if !r.cacheable() {
		t.Fatal("public response skipped")
	}
	for _, h := range []string{"Set-Cookie", "Cache-Control", "Vary", "Location", "Expires", "X-WP-Nonce", "Access-Control-Allow-Origin"} {
		r.header.Set(h, "private")
		if r.cacheable() {
			t.Errorf("cached response with %s", h)
		}
		r.header.Del(h)
	}
	r.header.Set("Vary", "Origin")
	if !r.cacheable() {
		t.Fatal("expected the absent Origin variant")
	}
	r.status = 403
	if r.cacheable() {
		t.Fatal("cached error")
	}
}

func TestPageRevision(t *testing.T) {
	c := new(pageCache)
	p := page{revision: "1", expires: time.Now().Add(time.Minute)}
	c.put("/", p)
	if _, ok := c.get("/", "1"); !ok {
		t.Fatal("missing warm entry")
	}
	if _, ok := c.get("/", "2"); ok {
		t.Fatal("stale after edit")
	}
	p.expires = time.Now().Add(-time.Second)
	c.put("/", p)
	if _, ok := c.get("/", "1"); ok {
		t.Fatal("expired entry")
	}
}

func TestAssetLoadersWithoutDatabase(t *testing.T) {
	s, err := open("test@tcp(127.0.0.1:1)/wp", "http://localhost", testSecret, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.pool.Close()
	for _, item := range []struct{ path, typ string }{
		{"/wp-admin/load-styles.php?load%5Bchunk_0%5D=dashicons,buttons", "text/css"},
		{"/wp-admin/load-scripts.php?load%5Bchunk_0%5D=jquery-core", "application/javascript"},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", item.path, nil))
		if w.Code != 200 || w.Body.Len() < 1000 || w.Header().Get("Content-Type") != item.typ+"; charset=UTF-8" || w.Header().Get("Cache-Control") == "" {
			t.Errorf("%s: %d %v %.140s", item.path, w.Code, w.Header(), w.Body.String())
		}
	}
}

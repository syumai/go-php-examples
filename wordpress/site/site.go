package site

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	php "github.com/syumai/go-php"
)

//go:embed bootstrap.php
var script string

//go:embed db.php
var dropin string

//go:embed admin.php
var adminPage string

var document = strings.NewReplacer("/*DB*/", dropin, "/*ADMIN*/", adminPage).Replace(script)
var slots = make(chan struct{}, 2)

func Handle(w http.ResponseWriter, r *http.Request) {
	db, err := database()
	if err != nil {
		http.Error(w, "Database unavailable", 503)
		return
	}
	render(w, r, db)
}

type request struct {
	Admin bool   `json:"admin"`
	Token string `json:"token"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func token(key string, hour int64) string {
	mac := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(mac, "publish:%d", hour)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func authorize(w http.ResponseWriter, r *http.Request, in *request) bool {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	password := os.Getenv("WP_ADMIN_PASSWORD")
	if len(password) < 16 {
		http.NotFound(w, r)
		return false
	}
	user, pass, ok := r.BasicAuth()
	if !ok || user != "admin" || !hmac.Equal([]byte(pass), []byte(password)) {
		w.Header().Set("WWW-Authenticate", `Basic realm="WordPress"`)
		http.Error(w, "Authentication required", 401)
		return false
	}
	hour := time.Now().Unix() / 3600
	in.Token = token(password, hour)
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
		if r.ParseForm() != nil {
			http.Error(w, "Invalid form", 400)
			return false
		}
		csrf := r.PostForm.Get("csrf")
		if !hmac.Equal([]byte(csrf), []byte(in.Token)) && !hmac.Equal([]byte(csrf), []byte(token(password, hour-1))) {
			http.Error(w, "Refresh the editor", 403)
			return false
		}
		in.Title = strings.TrimSpace(r.PostForm.Get("post_title"))
		in.Body = strings.TrimSpace(r.PostForm.Get("content"))
		if in.Title == "" || len(in.Title) > 500 || in.Body == "" || len(in.Body) > 100000 || strings.ContainsRune(in.Title+in.Body, 0) {
			http.Error(w, "Invalid title or body", 400)
			return false
		}
	}
	return true
}

func render(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	in := request{Admin: r.URL.Path == "/wp-admin" || r.URL.Query().Get("admin") == "1"}
	if r.Method != "GET" && r.Method != "HEAD" && !(r.Method == "POST" && in.Admin) {
		http.Error(w, "Method not allowed", 405)
		return
	}
	if in.Admin && !authorize(w, r, &in) {
		return
	}
	var id int64
	if p, ok := r.URL.Query()["p"]; ok {
		parsed, err := strconv.ParseInt(p[0], 10, 64)
		if len(p) != 1 || err != nil || parsed <= 0 || strconv.FormatInt(parsed, 10) != p[0] {
			http.NotFound(w, r)
			return
		}
		id = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		http.Error(w, "Busy", 503)
		return
	}
	b := &bridge{db: db}
	if r.Method == "POST" {
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
		if err != nil {
			http.Error(w, "Database unavailable", 503)
			return
		}
		defer tx.Rollback()
		b.tx = tx
	}
	data, _ := json.Marshal(in)
	prefix := fmt.Sprintf("$selected=%d; $request=json_decode(base64_decode('%s')); ?>", id, base64.StdEncoding.EncodeToString(data))
	image, err := core()
	if err != nil {
		http.Error(w, "Core unavailable", 503)
		return
	}
	var shutdown strings.Builder
	rt, err := php.New(php.Config{Image: image, Stdout: &shutdown})
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	if err = b.bind(rt); err != nil {
		rt.Close()
		http.Error(w, "Binding failed", 500)
		return
	}
	result, err := rt.Eval(ctx, prefix+document)
	if code, ok := php.ExitCode(err); ok && code == 0 {
		err = nil
	}
	closeErr := rt.Close()
	result.Stdout += shutdown.String()
	if b.failed {
		http.Error(w, "Database unavailable", 503)
		return
	}
	if err != nil || closeErr != nil || result.Error != nil {
		http.Error(w, "Rendering failed", 500)
		return
	}
	if b.tx != nil {
		if b.inserted <= 0 || strings.TrimSpace(result.Stdout) != fmt.Sprintf("PUBLISHED:%d", b.inserted) {
			http.Error(w, "Publishing failed", 500)
			return
		}
		if err = b.tx.Commit(); err != nil {
			http.Error(w, "Save failed", 503)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/?p=%d", b.inserted), 303)
		return
	}
	if result.Stdout == "NOT_FOUND" {
		http.NotFound(w, r)
		return
	}
	if !strings.Contains(result.Stdout, "</html>") {
		http.Error(w, "Rendering failed", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, result.Stdout)
}

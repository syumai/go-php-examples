// Package site mounts an embedded WordPress tree on net/http.
package site

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

//go:embed wp.zip
var archive []byte

type site struct {
	root    string
	files   fs.FS
	db      *database
	home    *url.URL
	secret  string
	image   func() (*php.Image, error)
	install bool
	slots   chan struct{}
	cache   *pageCache
}

func open(dsn, home, secret string, install bool) (*site, error) {
	u, err := url.Parse(home)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.User != nil || len(secret) < 32 {
		return nil, errors.New("set WP_URL to an origin and WP_SECRET to a long random secret")
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	if (u.Scheme != "https" && !(local && u.Scheme == "http")) || (install && !local) {
		return nil, errors.New("installation requires loopback and public URLs require HTTPS")
	}
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(z, "wordpress")
	if err != nil {
		return nil, err
	}
	db, err := connect(dsn)
	if err != nil {
		return nil, err
	}
	var cache *pageCache
	if !install && os.Getenv("WP_PAGE_CACHE") == "1" {
		cache = &pageCache{}
	}
	return &site{cache: cache,
		files: files, home: u, secret: secret,
		db: db, install: install, slots: make(chan struct{}, 2),
		image: sync.OnceValues(func() (*php.Image, error) {
			return php.PrepareFS(context.Background(), z)
		}),
	}, nil
}

var load = sync.OnceValues(func() (*site, error) {
	home := os.Getenv("WP_URL")
	if host := os.Getenv("VERCEL_URL"); home == "" && host != "" {
		home = "https://" + host
	}
	return open(os.Getenv("WP_MYSQL_DSN"), home, os.Getenv("WP_SECRET"), os.Getenv("WP_ALLOW_INSTALL") == "1")
})

func Handle(w http.ResponseWriter, r *http.Request) {
	s, err := load()
	if err != nil {
		log.Print(err)
		http.Error(w, "WordPress configuration required", 503)
		return
	}
	q := r.URL.Query()
	if raw := q.Get("__wp_path"); raw != "" || r.URL.Path == "/api/index" {
		r = r.Clone(r.Context())
		q.Del("__wp_path")
		q.Del("wp_path")
		r.URL.Path = "/" + strings.TrimPrefix(raw, "/")
		if r.URL.Path == "/wp-admin" {
			r.URL.Path += "/"
		}
		r.URL.RawPath = ""
		r.URL.RawQuery = q.Encode()
	}
	s.ServeHTTP(w, r)
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "wp-admin" {
		http.Redirect(w, r, "/wp-admin/", 302)
		return
	}
	if name == "wp-admin/" || name == "" {
		name += "index.php"
	}
	if !fs.ValidPath(strings.TrimSuffix(name, "/")) || strings.Contains(name, "\\") {
		http.NotFound(w, r)
		return
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".css", ".js", ".jpg", ".jpeg", ".gif", ".png", ".svg", ".webp", ".ico", ".woff", ".woff2", ".ttf", ".eot", ".avif":
		if strings.HasPrefix(name, "wp-includes/") || strings.HasPrefix(name, "wp-content/") || strings.HasPrefix(name, "wp-admin/") {
			// ZIP entries cannot seek. ServeContent needs a reader that can
			// rewind after MIME detection and handle browser range requests.
			if data, err := fs.ReadFile(s.files, name); err == nil {
				w.Header().Set("Cache-Control", "public, max-age=86400, s-maxage=86400")
				http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
				return
			}
		}
		http.NotFound(w, r)
		return
	case ".php":
		if !allowed(name, s.install) {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(s.files, name); err != nil {
			http.NotFound(w, r)
			return
		}
	default:
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		name = "index.php"
	}
	w.Header().Set("Cache-Control", "private, no-store")
	timeout := 45 * time.Second
	if s.install && name == "wp-admin/install.php" {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	m := &metrics{start: time.Now()}
	var key, version string
	state := "bypass"
	if s.cache != nil {
		key = publicKey(r)
	}
	if key != "" {
		start := time.Now()
		var err error
		version, err = revision(ctx, s.db.pool)
		m.queries++
		m.db += time.Since(start)
		if err != nil {
			key = ""
		} else if p, ok := s.cache.get(key, version); ok {
			m.send(w, 200, p.header, p.body, "hit")
			return
		} else {
			state = "miss"
		}
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		http.Error(w, "Busy", 503)
		return
	}
	if s.root != "" {
		req := r.Clone(ctx)
		req.Host = s.home.Host
		cfg := php.Config{Root: s.root, Env: []string{"WP_URL=" + s.home.String(), "WP_SECRET=" + s.secret, "WP_DATABASE=wordpress"}}
		phphttp.Options{DocumentRoot: "wordpress", Timeout: timeout}.Handler(cfg, "wordpress/"+name).ServeHTTP(w, req)
		return
	}
	image, err := s.image()
	if err != nil {
		log.Print(err)
		http.Error(w, "WordPress files unavailable", 500)
		return
	}
	// WordPress builds these bundles from its script registry and files.
	// Neither loader bootstraps wp-settings.php or accesses the database.
	if name == "wp-admin/load-styles.php" || name == "wp-admin/load-scripts.php" {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		w.Header().Del("Cache-Control")
		phphttp.Options{DocumentRoot: "wordpress"}.Handler(php.Config{Image: image}, "wordpress/"+name).ServeHTTP(w, r.WithContext(ctx))
		return
	}
	conn, err := s.db.pool.Conn(ctx)
	if err != nil {
		log.Print(err)
		http.Error(w, "Database unavailable", 503)
		return
	}
	defer conn.Close()
	req := r.Clone(ctx)
	req.Host = s.home.Host
	cfg := php.Config{Image: image, Env: []string{"WP_URL=" + s.home.String(), "WP_DATABASE=" + s.db.name, "WP_SECRET=" + s.secret}}
	opts := phphttp.Options{Timeout: timeout, DocumentRoot: "wordpress", Setup: func(p *php.PHP) error { return bind(p, conn, m) }}
	out := &response{header: make(http.Header), status: 200}
	opts.Handler(cfg, "wordpress/"+name).ServeHTTP(out, req)
	if s.cache != nil && m.dirty {
		start := time.Now()
		if err := invalidate(ctx, conn); err != nil {
			log.Print("WordPress cache invalidation failed: ", err)
		}
		m.queries++
		m.db += time.Since(start)
	} else if key != "" && out.cacheable() {
		s.cache.put(key, page{revision: version, expires: time.Now().Add(30 * time.Second), header: out.header, body: out.Bytes()})
	}
	m.send(w, out.status, out.header, out.Bytes(), state)
}

func allowed(name string, install bool) bool {
	switch name {
	case "index.php", "wp-login.php", "wp-comments-post.php", "wp-signup.php", "wp-activate.php":
		return true
	case "wp-admin/install.php":
		return install
	case "wp-admin/setup-config.php", "wp-admin/upgrade.php":
		return false
	}
	return path.Dir(name) == "wp-admin" && path.Ext(name) == ".php"
}

// Local initializes a private, persistent WordPress tree. Only the standalone
// loopback listener uses it. The deployed handlers continue to require MySQL.
func Local(root, home, secret string, plugin []byte) (http.Handler, error) {
	u, err := url.Parse(home)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || len(secret) < 32 {
		return nil, errors.New("invalid local configuration")
	}
	if _, err := os.Stat(root); errors.Is(err, os.ErrNotExist) {
		stage, err := os.MkdirTemp(filepath.Dir(root), ".wp-setup-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(stage)
		if err = unpackLocal(stage, plugin); err != nil {
			return nil, err
		}
		if err = os.Rename(stage, root); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	files := os.DirFS(filepath.Join(root, "wordpress"))
	if _, err := fs.Stat(files, "wp-config.php"); err != nil {
		return nil, err
	}
	s := &site{root: root, files: files, home: u, secret: secret, install: true, slots: make(chan struct{}, 1)}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != u.Host || strings.HasPrefix(r.URL.Path, "/wp-content/database/") {
			http.NotFound(w, r)
			return
		}
		s.ServeHTTP(w, r)
	}), nil
}

func unpackLocal(root string, plugin []byte) error {
	for _, bundle := range []struct {
		data []byte
		dir  string
	}{{archive, root}, {plugin, filepath.Join(root, "wordpress/wp-content/plugins")}} {
		z, err := zip.NewReader(bytes.NewReader(bundle.data), int64(len(bundle.data)))
		if err != nil {
			return err
		}
		if err = os.CopyFS(bundle.dir, z); err != nil {
			return err
		}
	}
	content := filepath.Join(root, "wordpress/wp-content")
	drop, err := os.ReadFile(filepath.Join(content, "plugins/sqlite-database-integration/db.copy"))
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(content, "db.php"), drop, 0600); err != nil {
		return err
	}

	// The plugin only needs the SQLite version for diagnostics. Query the
	// bundled PDO driver because this PHP build has no separate SQLite3 class.
	for _, file := range []string{"class-wp-sqlite-db.php", "class-wp-sqlite-translator.php"} {
		path := filepath.Join(content, "plugins/sqlite-database-integration/wp-includes/sqlite", file)
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src = bytes.ReplaceAll(src, []byte("SQLite3::version()['versionString']"), []byte("(new PDO('sqlite::memory:'))->getAttribute(PDO::ATTR_SERVER_VERSION)"))
		if err = os.WriteFile(path, src, 0600); err != nil {
			return err
		}
	}
	return nil
}

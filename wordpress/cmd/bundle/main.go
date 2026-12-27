// Bundle an unmodified release and two application configuration files.
package main

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run ./cmd/bundle /path/to/wordpress")
	}
	for _, name := range []string{"index.php", "wp-admin/index.php", "wp-includes/version.php", "wp-settings.php"} {
		_, err := fs.Stat(os.DirFS(os.Args[1]), name)
		check(err)
	}
	seen := make(map[string]bool)
	f, err := os.CreateTemp("site", "wp*.tmp")
	check(err)
	defer os.Remove(f.Name())
	z := zip.NewWriter(f)
	for _, dir := range []string{os.Args[1], "site/wordpress"} {
		tree := os.DirFS(dir)
		check(fs.WalkDir(tree, ".", func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(path.Base(name), ".") && name != "." && path.Base(name) != ".htaccess" {
				return &fs.PathError{Op: "bundle", Path: name, Err: fs.ErrInvalid}
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() || seen[name] {
				return &fs.PathError{Op: "bundle", Path: name, Err: fs.ErrInvalid}
			}
			seen[name] = true
			src, err := tree.Open(name)
			if err != nil {
				return err
			}
			defer src.Close()
			w, err := z.Create("wordpress/" + name)
			if err != nil {
				return err
			}
			_, err = io.Copy(w, src)
			return err
		}))
	}
	check(z.Close())
	check(f.Close())
	check(os.Rename(f.Name(), "site/wp.zip"))
}

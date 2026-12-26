// Bundle unmodified WordPress sources for request-scoped includes.
package main

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	src := os.DirFS(os.Args[1])
	f, err := os.Create("site/wp.zip")
	check(err)
	z := zip.NewWriter(f)
	check(fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		style := false
		switch name {
		case "wp-includes/css/buttons.min.css", "wp-admin/css/common.min.css", "wp-admin/css/forms.min.css", "wp-admin/css/admin-menu.min.css", "wp-admin/css/edit.min.css":
			style = true
		}
		if !style && name != "wp-settings.php" && !(strings.HasSuffix(name, ".php") && (strings.HasPrefix(name, "wp-includes/") || strings.HasPrefix(name, "wp-admin/"))) {
			return nil
		}
		w, err := z.Create(filepath.ToSlash(name))
		if err != nil {
			return err
		}
		b, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	}))
	db, err := z.Create("wp-content/db.php")
	check(err)
	_, err = db.Write([]byte("<?php journal_load_database();"))
	check(err)
	check(z.Close())
	check(f.Close())
}

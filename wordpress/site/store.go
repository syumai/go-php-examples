package site

import (
	"database/sql"
	_ "embed"
	"os"
	"sync"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

//go:embed seed.sql
var seed string

// Each server process shares one pool. Only the private demo database is seeded.
var database = sync.OnceValues(func() (*sql.DB, error) {
	return openStore(os.Getenv("WP_POSTGRES_URL"), os.Getenv("WP_SQLITE_PATH"))
})

func openStore(postgres, path string) (*sql.DB, error) {
	if postgres != "" {
		db, err := sql.Open("postgres", postgres)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(2)
		return db, nil
	}
	demo := path == ""
	if demo {
		path = ":memory:"
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if demo {
		if _, err = db.Exec(seed); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

type post struct {
	ID      int64
	Title   string `json:"post_title"`
	Excerpt string `json:"post_excerpt"`
	Content string `json:"post_content"`
}

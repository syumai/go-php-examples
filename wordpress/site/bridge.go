package site

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"sync"

	php "github.com/syumai/go-php"
)

//go:embed wp.zip
var archive []byte

var core = sync.OnceValues(func() (*php.Image, error) {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	return php.PrepareFS(context.Background(), z)
})

// Only these parameterized statements can cross the PHP boundary.
const listSQL = "SELECT id, post_title, post_excerpt, '' FROM wp_posts WHERE post_status='publish' AND post_type='post' ORDER BY id DESC LIMIT 50"
const findSQL = "SELECT id, post_title, post_excerpt, post_content FROM wp_posts WHERE post_status='publish' AND post_type='post' AND id=$1"
const insertSQL = "INSERT INTO wp_posts (id,post_title,post_excerpt,post_content,post_status,post_type) SELECT COALESCE(MAX(id),0)+1,$1,$2,$3,'publish','post' FROM wp_posts RETURNING id"

type bridge struct {
	db       *sql.DB
	tx       *sql.Tx
	inserted int64
	failed   bool
}

func (b *bridge) bind(rt *php.Runtime) error {
	return rt.Bind("wp_go_query", func(ctx context.Context, args []php.Value) (php.Value, error) {
		if len(args) != 1 {
			return php.Value{}, errors.New("missing query")
		}
		input, err := php.As[statement](args[0])
		if err != nil {
			return php.Value{}, err
		}
		reply, err := b.query(ctx, input)
		if err != nil {
			b.failed = true
			return php.Value{}, errors.New("query failed")
		}
		return php.ValueOf(reply), nil
	})
}

type statement struct {
	SQL                     string
	ID                      int64
	Title, Excerpt, Content string
}

func (b *bridge) query(ctx context.Context, req statement) (any, error) {
	var q interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	} = b.db
	if b.tx != nil {
		q = b.tx
	}
	var args []any
	switch req.SQL {
	case insertSQL:
		if b.tx == nil || b.inserted != 0 {
			return "", errors.New("write not authorized")
		}
		err := b.tx.QueryRowContext(ctx, req.SQL, req.Title, req.Excerpt, req.Content).Scan(&b.inserted)
		if err != nil {
			return "", err
		}
		return b.inserted, nil
	case listSQL:
	case findSQL:
		args = append(args, req.ID)
	default:
		return "", errors.New("unsupported query")
	}
	rows, err := q.QueryContext(ctx, req.SQL, args...)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	posts := []post{}
	for rows.Next() {
		var p post
		if err := rows.Scan(&p.ID, &p.Title, &p.Excerpt, &p.Content); err != nil {
			return "", err
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return posts, nil
}

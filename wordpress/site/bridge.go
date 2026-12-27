package site

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	php "github.com/syumai/go-php"
)

type database struct {
	pool *sql.DB
	name string
}

func connect(dsn string) (*database, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" || cfg.MultiStatements || cfg.AllowAllFiles {
		return nil, errors.New("invalid WP_MYSQL_DSN")
	}
	cfg.ParseTime = false
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["charset"] = "utf8mb4"
	cfg.Params["sql_mode"] = "''"
	pool, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(4)
	return &database{pool, cfg.DBName}, nil
}

type reply struct {
	Columns  []string   `json:"columns,omitempty"`
	Rows     [][][]byte `json:"rows"`
	Affected int64      `json:"affected"`
	ID       int64      `json:"id"`
	Error    string     `json:"error,omitempty"`
}

func query(ctx context.Context, c *sql.Conn, q string) (reply, error) {
	var result reply
	words := strings.Fields(q)
	if len(words) == 0 {
		return result, errors.New("empty query")
	}
	switch strings.ToUpper(words[0]) {
	case "SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "WITH":
		rows, err := c.QueryContext(ctx, q)
		if err != nil {
			return result, err
		}
		defer rows.Close()
		result.Columns, err = rows.Columns()
		if err != nil {
			return result, err
		}
		result.Rows = make([][][]byte, 0)
		dst := make([]any, len(result.Columns))
		for rows.Next() {
			values := make([][]byte, len(dst))
			for i := range dst {
				dst[i] = &values[i]
			}
			if err := rows.Scan(dst...); err != nil {
				return result, err
			}
			result.Rows = append(result.Rows, values)
		}
		return result, rows.Err()
	default:
		r, err := c.ExecContext(ctx, q)
		if err != nil {
			return result, err
		}
		result.ID, err = r.LastInsertId()
		if err != nil {
			return result, err
		}
		result.Affected, err = r.RowsAffected()
		return result, err
	}
}

func bind(p *php.PHP, c *sql.Conn, m *metrics) error {
	return p.Bind("wp_go_query", func(ctx context.Context, args []php.Value) (php.Value, error) {
		if len(args) != 1 {
			return php.Value{}, errors.New("missing query")
		}
		encoded, err := php.As[string](args[0])
		if err != nil {
			return php.Value{}, err
		}
		sqlText, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return php.Value{}, err
		}
		start := time.Now()
		result, err := query(ctx, c, string(sqlText))
		m.queries++
		m.db += time.Since(start)
		if result.Affected > 0 {
			m.dirty = true
		}
		if err != nil {
			result = reply{Error: err.Error()}
		}
		return php.ValueOf(result), nil
	})
}

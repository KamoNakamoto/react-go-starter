package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	_ "github.com/ncruces/go-sqlite3/driver"

	"github.com/KamoNakamoto/react-go-starter/backend/sql/migrations"
)

func Open(ctx context.Context, pool *pgxpool.Pool, path string) (*sql.DB, error) {
	schema := migrations.Accounts
	var store *sql.DB
	if pool != nil {
		store = stdlib.OpenDBFromPool(pool)
	} else {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		var err error
		store, err = sql.Open("sqlite3", "file:"+filepath.ToSlash(path)+"?_pragma=foreign_keys(1)")
		if err != nil {
			return nil, err
		}
		store.SetMaxOpenConns(1)
		schema = strings.Replace(schema, "BIGSERIAL", "INTEGER", 1)
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if _, err := store.ExecContext(ctx, schema); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}

package config

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bundebug"
)

type DBConfig struct {
	URL          string
	MaxOpenConns int
	MaxIdleConns int
	Debug        bool
	MaxLifetime  time.Duration
	MaxIdleTime  time.Duration
}

func ConnectDB(conf DBConfig) (*bun.DB, error) {
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(conf.URL)))

	sqldb.SetMaxOpenConns(conf.MaxOpenConns)
	sqldb.SetMaxIdleConns(conf.MaxIdleConns)
	sqldb.SetConnMaxLifetime(conf.MaxLifetime)
	sqldb.SetConnMaxIdleTime(conf.MaxIdleTime)

	db := bun.NewDB(sqldb, pgdialect.New())

	db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithEnabled(conf.Debug),
		bundebug.WithVerbose(conf.Debug),
	))

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return db, nil
}

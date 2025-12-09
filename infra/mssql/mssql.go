package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	DBName   string
	MaxOpen  int
	MaxIdle  int
	Timeout  time.Duration
}

func NewDB(cfg Config) (*sql.DB, error) {
	q := url.Values{}
	q.Add("database", cfg.DBName)

	conn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?%s",
		cfg.Username, url.QueryEscape(cfg.Password), cfg.Host, cfg.Port, q.Encode())
	db, err := sql.Open("sqlserver", conn)

	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(cfg.MaxOpen)
	db.SetMaxIdleConns(cfg.MaxIdle)
	db.SetConnMaxIdleTime(cfg.Timeout)

	context, cancel := context.WithTimeout(context.Background(), cfg.Timeout)

	defer cancel()
	if err := db.PingContext(context); err != nil {
		return nil, err
	}

	return db, nil
}

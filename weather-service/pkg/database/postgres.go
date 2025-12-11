package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Postgres struct {
	DB *pgx.Conn
}

func NewPostgres() *Postgres {
	return &Postgres{}
}

func (p *Postgres) Connection(cfg Config) error {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
	db, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		return err
	}
	p.DB = db
	return nil
}

func (p *Postgres) Close() error {
	return p.DB.Close(context.Background())
}

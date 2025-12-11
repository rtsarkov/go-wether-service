package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	weather_city "github.com/rtsarkov/go-wether-service/internal/weather/city"
)

type PostgresRepository struct {
	db *pgx.Conn
}

func NewPostgresRepository(db *pgx.Conn) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) GetCityWeather(city string) (*weather_city.City, error) {
	ctx := context.Background()
	var City weather_city.City
	tableName := pgx.Identifier{TABLE_NAME}

	sql := fmt.Sprintf("select name, timestamp,temperature from %s where name = $1 order by timestamp desc limit 1", tableName.Sanitize())
	err := r.db.QueryRow(ctx, sql, city).Scan(&City.Name, &City.Timestamp, &City.Temperature)
	if err != nil {
		return nil, err
	}
	return &City, nil
}

func (r *PostgresRepository) InsertCityWeather(city string, temperature float64, time time.Time) error {
	ctx := context.Background()
	tableName := pgx.Identifier{TABLE_NAME}

	sql := fmt.Sprintf("insert into %s (name, timestamp, temperature) values ($1, $2, $3)", tableName.Sanitize())
	_, err := r.db.Exec(ctx, sql, city, time, temperature)
	if err != nil {
		return err
	}
	return nil
}

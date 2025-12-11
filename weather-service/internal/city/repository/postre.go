package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rtsarkov/go-wether-service/internal/city"
)

type PostgresCityRepository struct {
	conn *pgx.Conn
}

func NewPostgresCityRepository(conn *pgx.Conn) *PostgresCityRepository {
	return &PostgresCityRepository{conn: conn}
}

func (r *PostgresCityRepository) Get(name string) (*city.City, error) {
	var cityWeather city.City
	tableName := pgx.Identifier{city.TABLE_NAME}
	sql := fmt.Sprintf("SELECT name, latitude, longitude FROM %s WHERE name = $1 limit 1", tableName.Sanitize())
	err := r.conn.QueryRow(context.Background(), sql, name).Scan(
		&cityWeather.Name,
		&cityWeather.Latitude,
		&cityWeather.Longitude,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, city.ErrCityNotFound
		}
		return nil, err
	}
	return &cityWeather, nil
}
func (r *PostgresCityRepository) GetAll() ([]city.City, error) {
	var cities []city.City
	tableName := pgx.Identifier{city.TABLE_NAME}
	sql := fmt.Sprintf("SELECT name, latitude, longitude FROM %s", tableName.Sanitize())
	rows, err := r.conn.Query(context.Background(), sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cityWeather city.City
		err := rows.Scan(
			&cityWeather.Name,
			&cityWeather.Latitude,
			&cityWeather.Longitude,
		)
		if err != nil {
			return nil, err
		}
		cities = append(cities, cityWeather)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cities, nil
}

func (r *PostgresCityRepository) Create(city *city.City) error {
	exCity, err := r.Get(city.Name)
	if exCity != nil {
		return nil
	}
	_, err = r.conn.Exec(
		context.Background(),
		"INSERT INTO cities (name, latitude, longitude) VALUES ($1, $2, $3)",
		city.Name, city.Latitude, city.Longitude)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresCityRepository) Delete(name string) error {
	_, err := r.conn.Exec(context.Background(), "DELETE FROM cities WHERE name = $1", name)
	if err != nil {
		return err
	}
	return nil
}

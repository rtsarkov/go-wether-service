package repository

import (
	"time"

	weather_city "github.com/rtsarkov/go-wether-service/internal/weather/city"
)

const TABLE_NAME = "readings"

type Repository interface {
	GetCityWeather(city string) (*weather_city.City, error)
	InsertCityWeather(city string, temperature float64, time time.Time) error
}

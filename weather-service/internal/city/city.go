package city

import "errors"

const TABLE_NAME = "cities"

var ErrCityNotFound = errors.New("city not found")

type City struct {
	Name      string  `db:"name"`
	Latitude  float64 `db:"latitude"`
	Longitude float64 `db:"longitude"`
}

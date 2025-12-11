package repository

import "github.com/rtsarkov/go-wether-service/internal/city"

type Repository interface {
	Create(city *city.City) error
	Get(name string) (*city.City, error)
	Delete(name string) error
	GetAll() ([]city.City, error)
}

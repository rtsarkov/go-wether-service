package cache

type Cache interface {
	Get(key string) (*City, error)
	Set(key string, value *City) error
	Warmup() error
}

type City struct {
	Name      string
	Latitude  float64
	Longitude float64
}

package cache

import "sync"

type SimpleCache struct {
	data map[string]*City
	mu   sync.RWMutex
}

func NewSimpleCache() *SimpleCache {
	return &SimpleCache{
		data: make(map[string]*City),
	}
}

func (c *SimpleCache) Get(key string) (*City, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, ok := c.data[key]
	if !ok {
		return nil, nil
	}
	return value, nil
}

func (c *SimpleCache) Set(key string, value *City) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value
	return nil
}

func (c *SimpleCache) Warmup() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key, value := range c.data {
		if err := c.Set(key, value); err != nil {
			return err
		}
	}
	return nil
}

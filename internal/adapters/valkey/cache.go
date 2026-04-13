package valkey

import (
	"github.com/valkey-io/valkey-go"
)

type Cache struct {
	client *valkey.Client
}

func NewCache(client *valkey.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) Set(key string, value string) error {
	return c.client.Set(key, value, 0).Err()
}

func (c *Cache) Get(key string) (string, error) {
	return c.client.Get(key).Result()
}

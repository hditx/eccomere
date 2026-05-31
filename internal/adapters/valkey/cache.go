package valkey

import (
	"context"
	"errors"

	"github.com/valkey-io/valkey-go"
)

type Cache struct {
	client valkey.Client
}

func NewCache(client valkey.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) Set(key string, value string) error {
	return c.client.Do(
		context.Background(),
		c.client.B().Set().Key(key).Value(value).Build(),
	).Error()
}

func (c *Cache) Get(key string) (string, error) {
	resp := c.client.Do(
		context.Background(),
		c.client.B().Get().Key(key).Build(),
	)
	if err := resp.Error(); err != nil {
		if valkey.IsValkeyNil(err) {
			return "", errors.New("key not found")
		}
		return "", err
	}
	return resp.ToString()
}

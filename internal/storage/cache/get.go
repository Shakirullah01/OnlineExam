package cache

import "context"

func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	return c.db.Get(ctx, key).Bytes()
}

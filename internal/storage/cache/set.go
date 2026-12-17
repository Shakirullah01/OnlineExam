package cache

import "context"

func (c *Cache) Set(ctx context.Context, key string, value []byte) error {
	return c.db.Set(ctx, key, value, 0).Err()
}

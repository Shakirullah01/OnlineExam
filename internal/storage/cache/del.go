package cache

import "context"

func (c *Cache) Del(ctx context.Context, key string) error {
	return c.db.Del(ctx, key).Err()
}

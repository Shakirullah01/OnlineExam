package resultService

import "context"

func (s *ResultService) Health(ctx context.Context) error {
	return s.storage.Ping(ctx)
}

package examService

import "context"

func (s *ExamService) Health(ctx context.Context) error {
	return s.storage.Ping(ctx)
}

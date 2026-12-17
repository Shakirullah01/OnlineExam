package examService

import "context"

func (s *ExamService) MarkGraded(ctx context.Context, attemptID int64) error {
	return s.storage.MarkGraded(ctx, attemptID)
}

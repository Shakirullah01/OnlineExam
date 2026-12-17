package resultService

import (
	"context"
	"time"
)

func (s *ResultService) SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error {
	return s.storage.SaveSubmission(ctx, attemptID, examID, studentID, at)
}

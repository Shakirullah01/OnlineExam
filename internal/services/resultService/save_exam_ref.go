package resultService

import "context"

func (s *ResultService) SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error {
	return s.storage.SaveExamRef(ctx, examID, title, teacherID)
}

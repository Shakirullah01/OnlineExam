package examService

import (
	"context"
	"encoding/json"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *ExamService) ListExams(ctx context.Context) ([]models.Exam, error) {
	if raw, err := s.cache.Get(ctx, "exams:all"); err == nil {
		var list []models.Exam
		if json.Unmarshal(raw, &list) == nil {
			return list, nil
		}
	}
	list, err := s.storage.ListExams(ctx)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(list); err == nil {
		_ = s.cache.Set(ctx, "exams:all", raw)
	}
	return list, nil
}

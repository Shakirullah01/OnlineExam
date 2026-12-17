package examService

import (
	"context"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *ExamService) CreateExam(ctx context.Context, in models.ExamInput) (int64, error) {
	if err := validateExam(in); err != nil {
		return 0, err
	}
	id, err := s.storage.CreateExam(ctx, in)
	if err != nil {
		return 0, err
	}
	_ = s.cache.Del(ctx, "exams:all")
	s.events.Publish(ctx, s.created, models.ExamCreatedEvent{ExamID: id, Title: in.Title, TeacherID: in.TeacherID})
	return id, nil
}

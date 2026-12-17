package examService

import (
	"context"
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

func (s *ExamService) StartAttempt(ctx context.Context, examID, studentID int64) (models.Attempt, error) {
	if examID <= 0 || studentID <= 0 {
		return models.Attempt{}, errors.New("invalid ids")
	}
	title, err := s.storage.GetExamTitle(ctx, examID)
	if errors.Is(err, examstorage.ErrNotFound) {
		return models.Attempt{}, ErrNotFound
	}
	if err != nil {
		return models.Attempt{}, err
	}
	id, status, err := s.storage.GetOrCreateAttempt(ctx, examID, studentID)
	if err != nil {
		return models.Attempt{}, err
	}
	if status != "started" {
		return models.Attempt{}, ErrConflict
	}
	qs, err := s.storage.LoadQuestions(ctx, examID)
	if err != nil {
		return models.Attempt{}, err
	}
	return models.Attempt{ID: id, ExamID: examID, Title: title, Questions: qs}, nil
}

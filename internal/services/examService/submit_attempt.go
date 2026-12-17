package examService

import (
	"context"
	"errors"
	"time"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

func (s *ExamService) SubmitAttempt(ctx context.Context, attemptID int64, answers []models.Answer) (models.Grade, error) {
	if attemptID <= 0 {
		return models.Grade{}, errors.New("invalid attempt")
	}
	examID, studentID, status, err := s.storage.GetAttempt(ctx, attemptID)
	if errors.Is(err, examstorage.ErrNotFound) {
		return models.Grade{}, ErrNotFound
	}
	if err != nil {
		return models.Grade{}, err
	}
	if status != "started" {
		return models.Grade{}, ErrConflict
	}

	key, err := s.storage.LoadAnswerKey(ctx, examID)
	if err != nil {
		return models.Grade{}, err
	}
	if len(answers) != len(key) {
		return models.Grade{}, errors.New("answer all questions")
	}
	if err := s.storage.SubmitAttempt(ctx, attemptID, answers); err != nil {
		if errors.Is(err, examstorage.ErrConflict) {
			return models.Grade{}, ErrConflict
		}
		return models.Grade{}, err
	}

	req := &result_api.CalculateRequest{AttemptId: attemptID, ExamId: examID, StudentId: studentID}
	for _, a := range answers {
		req.Answers = append(req.Answers, &result_api.Answer{
			SelectedOption: int32(a.SelectedOption), CorrectOption: int32(key[a.QuestionID]),
		})
	}
	graded, err := s.grader.CalculateResult(ctx, req)
	if err != nil {
		return models.Grade{}, err
	}

	s.events.Publish(ctx, s.submitted, models.ExamSubmittedEvent{
		AttemptID: attemptID, ExamID: examID, StudentID: studentID, SubmittedAt: time.Now().UTC(),
	})
	return models.Grade{
		AttemptID: attemptID, CorrectCount: graded.CorrectCount,
		TotalQuestions: graded.TotalQuestions, Percentage: graded.Percentage,
	}, nil
}

package resultService

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *ResultService) Calculate(ctx context.Context, attemptID, examID, studentID int64, answers []models.CheckedAnswer) (int, int, int, error) {
	if attemptID <= 0 || examID <= 0 || studentID <= 0 || len(answers) == 0 {
		return 0, 0, 0, errors.New("invalid request")
	}
	correct, total := 0, len(answers)
	for _, a := range answers {
		if a.Selected == a.Correct {
			correct++
		}
	}
	pct := correct * 100 / total
	if err := s.storage.SaveResult(ctx, attemptID, examID, studentID, correct, total, pct); err != nil {
		return 0, 0, 0, err
	}
	view := models.Result{
		AttemptID: attemptID, ExamID: examID, StudentID: studentID,
		Title: s.storage.GetExamTitle(ctx, examID),
		CorrectCount: correct, TotalQuestions: total, Percentage: pct,
	}
	if raw, err := json.Marshal(view); err == nil {
		_ = s.cache.Set(ctx, fmt.Sprintf("result:%d", attemptID), raw)
	}
	s.events.Publish(ctx, s.topic, models.ResultCalculatedEvent{AttemptID: attemptID})
	return correct, total, pct, nil
}

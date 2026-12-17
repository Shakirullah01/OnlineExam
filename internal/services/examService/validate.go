package examService

import (
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func validateExam(in models.ExamInput) error {
	if in.Title == "" || in.TeacherID <= 0 || in.DurationMinutes <= 0 || len(in.Questions) == 0 {
		return errors.New("invalid exam")
	}
	for _, q := range in.Questions {
		if q.Body == "" || q.CorrectOption < 1 || q.CorrectOption > 4 || len(q.Options) != 4 {
			return errors.New("invalid question")
		}
	}
	return nil
}

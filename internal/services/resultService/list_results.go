package resultService

import (
	"context"
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *ResultService) List(ctx context.Context, studentID int64) ([]models.Result, error) {
	if studentID <= 0 {
		return nil, errors.New("invalid student")
	}
	return s.storage.ListByStudent(ctx, studentID)
}

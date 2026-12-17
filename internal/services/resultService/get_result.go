package resultService

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/storage/resultstorage"
)

func (s *ResultService) Get(ctx context.Context, attemptID int64) (models.Result, error) {
	if attemptID <= 0 {
		return models.Result{}, errors.New("invalid attempt")
	}
	if raw, err := s.cache.Get(ctx, fmt.Sprintf("result:%d", attemptID)); err == nil {
		var r models.Result
		if json.Unmarshal(raw, &r) == nil {
			return r, nil
		}
	}
	r, err := s.storage.GetByAttempt(ctx, attemptID)
	if errors.Is(err, resultstorage.ErrNotFound) {
		return models.Result{}, ErrNotFound
	}
	return r, err
}

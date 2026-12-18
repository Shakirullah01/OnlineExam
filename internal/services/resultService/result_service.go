package resultService

import (
	"context"
	"errors"
	"time"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

var ErrNotFound = errors.New("not found")

type ResultStorage interface {
	Ping(ctx context.Context) error
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error
	SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, pct int) error
	GetExamTitle(ctx context.Context, examID int64) string
	ListByStudent(ctx context.Context, studentID int64) ([]models.Result, error)
	GetByAttempt(ctx context.Context, attemptID int64) (models.Result, error)
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, value any)
}

type ResultService struct {
	storage ResultStorage
	cache   Cache
	events  EventPublisher
	topic   string
}

func NewResultService(storage ResultStorage, cache Cache, events EventPublisher, topic string) *ResultService {
	return &ResultService{storage: storage, cache: cache, events: events, topic: topic}
}

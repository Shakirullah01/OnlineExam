package resultService

import (
	"context"
	"errors"
	"time"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	eventproducer "github.com/Shakirullah01/OnlineExam/internal/producer/event_producer"
	"github.com/Shakirullah01/OnlineExam/internal/storage/cache"
)

var ErrNotFound = errors.New("not found")

type resultStorage interface {
	Ping(ctx context.Context) error
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error
	SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, pct int) error
	GetExamTitle(ctx context.Context, examID int64) string
	ListByStudent(ctx context.Context, studentID int64) ([]models.Result, error)
	GetByAttempt(ctx context.Context, attemptID int64) (models.Result, error)
}

type ResultService struct {
	storage resultStorage
	cache   *cache.Cache
	events  *eventproducer.EventProducer
	topic   string
}

func NewResultService(storage resultStorage, cache *cache.Cache, events *eventproducer.EventProducer, topic string) *ResultService {
	return &ResultService{storage: storage, cache: cache, events: events, topic: topic}
}

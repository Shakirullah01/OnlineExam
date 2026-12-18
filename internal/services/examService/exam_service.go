package examService

import (
	"context"
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type ExamStorage interface {
	Ping(ctx context.Context) error
	CreateExam(ctx context.Context, in models.ExamInput) (int64, error)
	ListExams(ctx context.Context) ([]models.Exam, error)
	GetExamTitle(ctx context.Context, examID int64) (string, error)
	GetOrCreateAttempt(ctx context.Context, examID, studentID int64) (int64, string, error)
	LoadQuestions(ctx context.Context, examID int64) ([]models.Question, error)
	GetAttempt(ctx context.Context, attemptID int64) (int64, int64, string, error)
	LoadAnswerKey(ctx context.Context, examID int64) (map[int64]int, error)
	SubmitAttempt(ctx context.Context, attemptID int64, answers []models.Answer) error
	MarkGraded(ctx context.Context, attemptID int64) error
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
	Del(ctx context.Context, key string) error
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, value any)
}

type ExamService struct {
	storage   ExamStorage
	cache     Cache
	events    EventPublisher
	grader    result_api.ResultClient
	created   string
	submitted string
}

func NewExamService(storage ExamStorage, cache Cache, events EventPublisher, grader result_api.ResultClient, created, submitted string) *ExamService {
	return &ExamService{storage: storage, cache: cache, events: events, grader: grader, created: created, submitted: submitted}
}

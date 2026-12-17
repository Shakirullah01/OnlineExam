package examService

import (
	"context"
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	eventproducer "github.com/Shakirullah01/OnlineExam/internal/producer/event_producer"
	"github.com/Shakirullah01/OnlineExam/internal/storage/cache"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type examStorage interface {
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

type ExamService struct {
	storage   examStorage
	cache     *cache.Cache
	events    *eventproducer.EventProducer
	grader    result_api.ResultClient
	created   string
	submitted string
}

func NewExamService(storage examStorage, cache *cache.Cache, events *eventproducer.EventProducer, grader result_api.ResultClient, created, submitted string) *ExamService {
	return &ExamService{storage: storage, cache: cache, events: events, grader: grader, created: created, submitted: submitted}
}

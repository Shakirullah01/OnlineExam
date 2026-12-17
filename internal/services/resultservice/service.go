package resultservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/producer"
	"github.com/Shakirullah01/OnlineExam/internal/storage/resultstorage"
)

type Storage interface {
	Ping(ctx context.Context) error
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, submittedAt time.Time) error
	SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, percentage int) error
	GetScore(ctx context.Context, attemptID int64) (int, int, int, error)
	GetExamTitle(ctx context.Context, examID int64) string
	ListByStudent(ctx context.Context, studentID int64) ([]models.ResultView, error)
	GetByAttempt(ctx context.Context, attemptID int64) (models.ResultView, error)
}

type ResultService struct {
	storage               Storage
	cache                 *redis.Client
	events                *producer.Producer
	resultCalculatedTopic string
}

func New(storage Storage, cache *redis.Client, events *producer.Producer, resultCalculatedTopic string) *ResultService {
	return &ResultService{
		storage:               storage,
		cache:                 cache,
		events:                events,
		resultCalculatedTopic: resultCalculatedTopic,
	}
}

func (s *ResultService) Health(ctx context.Context) error {
	return s.storage.Ping(ctx)
}

func (s *ResultService) Calculate(ctx context.Context, attemptID, examID, studentID int64, answers []models.CheckedAnswer) (correct, total, percentage int, err error) {
	if attemptID <= 0 || examID <= 0 || studentID <= 0 || len(answers) == 0 {
		return 0, 0, 0, errors.New("attempt, exam, student, and answers are required")
	}
	for _, a := range answers {
		if a.Selected < 1 || a.Selected > 4 || a.Correct < 1 || a.Correct > 4 {
			return 0, 0, 0, errors.New("options must be 1, 2, 3, or 4")
		}
	}

	correct, total, percentage = grade(answers)
	if err := s.storage.SaveResult(ctx, attemptID, examID, studentID, correct, total, percentage); err != nil {
		return 0, 0, 0, err
	}
	correct, total, percentage, err = s.storage.GetScore(ctx, attemptID)
	if err != nil {
		return 0, 0, 0, err
	}

	view := models.ResultView{
		AttemptID: attemptID, ExamID: examID, StudentID: studentID,
		Title: s.storage.GetExamTitle(ctx, examID),
		CorrectCount: correct, TotalQuestions: total, Percentage: percentage,
	}
	if body, err := json.Marshal(view); err == nil {
		if err := s.cache.Set(ctx, resultKey(attemptID), body, 0).Err(); err != nil {
			log.Println(err)
		}
	}
	s.events.Publish(ctx, s.resultCalculatedTopic, map[string]any{"attempt_id": attemptID})
	return correct, total, percentage, nil
}

func (s *ResultService) List(ctx context.Context, studentID int64) ([]models.ResultView, error) {
	if studentID <= 0 {
		return nil, errors.New("student_id must be a positive number")
	}
	return s.storage.ListByStudent(ctx, studentID)
}

func (s *ResultService) Get(ctx context.Context, attemptID int64) (models.ResultView, error) {
	if attemptID <= 0 {
		return models.ResultView{}, errors.New("attempt id must be a positive number")
	}
	cached, err := s.cache.Get(ctx, resultKey(attemptID)).Bytes()
	if err == nil {
		var view models.ResultView
		if err := json.Unmarshal(cached, &view); err == nil {
			return view, nil
		}
	}
	if err != nil && err != redis.Nil {
		log.Println(err)
	}

	view, err := s.storage.GetByAttempt(ctx, attemptID)
	if errors.Is(err, resultstorage.ErrNotFound) {
		return models.ResultView{}, ErrNotFound
	}
	if err != nil {
		return models.ResultView{}, err
	}
	body, err := json.Marshal(view)
	if err != nil {
		return models.ResultView{}, err
	}
	if err := s.cache.Set(ctx, resultKey(attemptID), body, 0).Err(); err != nil {
		log.Println(err)
	}
	return view, nil
}

func (s *ResultService) SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error {
	return s.storage.SaveExamRef(ctx, examID, title, teacherID)
}

func (s *ResultService) SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, submittedAt time.Time) error {
	return s.storage.SaveSubmission(ctx, attemptID, examID, studentID, submittedAt)
}

func grade(answers []models.CheckedAnswer) (correct, total, percentage int) {
	total = len(answers)
	for _, a := range answers {
		if a.Selected == a.Correct {
			correct++
		}
	}
	if total == 0 {
		return 0, 0, 0
	}
	percentage = correct * 100 / total
	return
}

func resultKey(attemptID int64) string {
	return fmt.Sprintf("result:attempt:%d", attemptID)
}

var ErrNotFound = errors.New("not found")

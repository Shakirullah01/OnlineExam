package mocks

import (
	"context"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/stretchr/testify/mock"
)

type ExamStorage struct{ mock.Mock }

func NewExamStorage(t interface {
	mock.TestingT
	Cleanup(func())
}) *ExamStorage {
	m := &ExamStorage{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *ExamStorage) Ping(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}
func (m *ExamStorage) CreateExam(ctx context.Context, in models.ExamInput) (int64, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(int64), args.Error(1)
}
func (m *ExamStorage) ListExams(ctx context.Context) ([]models.Exam, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.Exam), args.Error(1)
}
func (m *ExamStorage) GetExamTitle(ctx context.Context, examID int64) (string, error) {
	args := m.Called(ctx, examID)
	return args.String(0), args.Error(1)
}
func (m *ExamStorage) GetOrCreateAttempt(ctx context.Context, examID, studentID int64) (int64, string, error) {
	args := m.Called(ctx, examID, studentID)
	return args.Get(0).(int64), args.String(1), args.Error(2)
}
func (m *ExamStorage) LoadQuestions(ctx context.Context, examID int64) ([]models.Question, error) {
	args := m.Called(ctx, examID)
	return args.Get(0).([]models.Question), args.Error(1)
}
func (m *ExamStorage) GetAttempt(ctx context.Context, attemptID int64) (int64, int64, string, error) {
	args := m.Called(ctx, attemptID)
	return args.Get(0).(int64), args.Get(1).(int64), args.String(2), args.Error(3)
}
func (m *ExamStorage) LoadAnswerKey(ctx context.Context, examID int64) (map[int64]int, error) {
	args := m.Called(ctx, examID)
	return args.Get(0).(map[int64]int), args.Error(1)
}
func (m *ExamStorage) SubmitAttempt(ctx context.Context, attemptID int64, answers []models.Answer) error {
	return m.Called(ctx, attemptID, answers).Error(0)
}
func (m *ExamStorage) MarkGraded(ctx context.Context, attemptID int64) error {
	return m.Called(ctx, attemptID).Error(0)
}

type Cache struct{ mock.Mock }

func NewCache(t interface {
	mock.TestingT
	Cleanup(func())
}) *Cache {
	m := &Cache{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}
func (m *Cache) Set(ctx context.Context, key string, value []byte) error {
	return m.Called(ctx, key, value).Error(0)
}
func (m *Cache) Del(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

type EventPublisher struct{ mock.Mock }

func NewEventPublisher(t interface {
	mock.TestingT
	Cleanup(func())
}) *EventPublisher {
	m := &EventPublisher{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *EventPublisher) Publish(ctx context.Context, topic string, value any) {
	m.Called(ctx, topic, value)
}

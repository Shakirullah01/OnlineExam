package mocks

import (
	"context"
	"time"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/stretchr/testify/mock"
)

type ResultStorage struct{ mock.Mock }

func NewResultStorage(t interface {
	mock.TestingT
	Cleanup(func())
}) *ResultStorage {
	m := &ResultStorage{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *ResultStorage) Ping(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}
func (m *ResultStorage) SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error {
	return m.Called(ctx, examID, title, teacherID).Error(0)
}
func (m *ResultStorage) SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error {
	return m.Called(ctx, attemptID, examID, studentID, at).Error(0)
}
func (m *ResultStorage) SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, pct int) error {
	return m.Called(ctx, attemptID, examID, studentID, correct, total, pct).Error(0)
}
func (m *ResultStorage) GetExamTitle(ctx context.Context, examID int64) string {
	return m.Called(ctx, examID).String(0)
}
func (m *ResultStorage) ListByStudent(ctx context.Context, studentID int64) ([]models.Result, error) {
	args := m.Called(ctx, studentID)
	return args.Get(0).([]models.Result), args.Error(1)
}
func (m *ResultStorage) GetByAttempt(ctx context.Context, attemptID int64) (models.Result, error) {
	args := m.Called(ctx, attemptID)
	return args.Get(0).(models.Result), args.Error(1)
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

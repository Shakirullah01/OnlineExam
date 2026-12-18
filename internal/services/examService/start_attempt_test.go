package examService

import (
	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
	"gotest.tools/v3/assert"
)

func (s *ExamServiceSuite) TestStartAttemptSuccess() {
	s.storage.On("GetExamTitle", s.ctx, int64(1)).Return("Quiz", nil)
	s.storage.On("GetOrCreateAttempt", s.ctx, int64(1), int64(2)).Return(int64(10), "started", nil)
	s.storage.On("LoadQuestions", s.ctx, int64(1)).Return([]models.Question{{ID: 1, Body: "Q"}}, nil)

	got, err := s.svc.StartAttempt(s.ctx, 1, 2)
	assert.NilError(s.T(), err)
	assert.Equal(s.T(), int64(10), got.ID)
}

func (s *ExamServiceSuite) TestStartAttemptNotFound() {
	s.storage.On("GetExamTitle", s.ctx, int64(9)).Return("", examstorage.ErrNotFound)
	_, err := s.svc.StartAttempt(s.ctx, 9, 1)
	assert.ErrorIs(s.T(), err, ErrNotFound)
}

func (s *ExamServiceSuite) TestStartAttemptInvalid() {
	_, err := s.svc.StartAttempt(s.ctx, 0, 1)
	assert.ErrorContains(s.T(), err, "invalid ids")
}

func (s *ExamServiceSuite) TestStartAttemptConflict() {
	s.storage.On("GetExamTitle", s.ctx, int64(1)).Return("Quiz", nil)
	s.storage.On("GetOrCreateAttempt", s.ctx, int64(1), int64(2)).Return(int64(10), "submitted", nil)
	_, err := s.svc.StartAttempt(s.ctx, 1, 2)
	assert.ErrorIs(s.T(), err, ErrConflict)
}

package resultService

import (
	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/stretchr/testify/mock"
	"gotest.tools/v3/assert"
)

func (s *ResultServiceSuite) TestCalculateSuccess() {
	answers := []models.CheckedAnswer{{Selected: 2, Correct: 2}}
	s.storage.On("SaveResult", s.ctx, int64(1), int64(2), int64(3), 1, 1, 100).Return(nil)
	s.storage.On("GetExamTitle", s.ctx, int64(2)).Return("Quiz")
	s.cache.On("Set", s.ctx, "result:1", mock.Anything).Return(nil)
	s.events.On("Publish", s.ctx, "result.calculated", mock.Anything)

	c, _, p, err := s.svc.Calculate(s.ctx, 1, 2, 3, answers)
	assert.NilError(s.T(), err)
	assert.Equal(s.T(), 1, c)
	assert.Equal(s.T(), 100, p)
}

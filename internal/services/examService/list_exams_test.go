package examService

import (
	"errors"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/stretchr/testify/mock"
	"gotest.tools/v3/assert"
)

func (s *ExamServiceSuite) TestListExamsFromStorage() {
	want := []models.Exam{{ID: 1, Title: "Quiz"}}
	s.cache.On("Get", s.ctx, "exams:all").Return(nil, errors.New("miss"))
	s.storage.On("ListExams", s.ctx).Return(want, nil)
	s.cache.On("Set", s.ctx, "exams:all", mock.Anything).Return(nil)

	got, err := s.svc.ListExams(s.ctx)
	assert.NilError(s.T(), err)
	assert.Equal(s.T(), 1, len(got))
}

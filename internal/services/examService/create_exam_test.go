package examService

import (
	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/stretchr/testify/mock"
	"gotest.tools/v3/assert"
)

func (s *ExamServiceSuite) TestCreateExamSuccess() {
	in := models.ExamInput{
		Title: "Quiz", TeacherID: 1, DurationMinutes: 10,
		Questions: []models.QuestionInput{{Body: "2+2?", CorrectOption: 2, Options: []string{"1", "2", "3", "4"}}},
	}
	s.storage.On("CreateExam", s.ctx, in).Return(int64(1), nil)
	s.cache.On("Del", s.ctx, "exams:all").Return(nil)
	s.events.On("Publish", s.ctx, "exam.created", mock.Anything)

	id, err := s.svc.CreateExam(s.ctx, in)
	assert.NilError(s.T(), err)
	assert.Equal(s.T(), int64(1), id)
}

func (s *ExamServiceSuite) TestCreateExamInvalid() {
	_, err := s.svc.CreateExam(s.ctx, models.ExamInput{})
	assert.ErrorContains(s.T(), err, "invalid exam")
}

package examService

import "gotest.tools/v3/assert"

func (s *ExamServiceSuite) TestHealth() {
	s.storage.On("Ping", s.ctx).Return(nil)
	assert.NilError(s.T(), s.svc.Health(s.ctx))
}

func (s *ExamServiceSuite) TestMarkGraded() {
	s.storage.On("MarkGraded", s.ctx, int64(5)).Return(nil)
	assert.NilError(s.T(), s.svc.MarkGraded(s.ctx, 5))
}

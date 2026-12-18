package resultService

import "gotest.tools/v3/assert"

func (s *ResultServiceSuite) TestHealth() {
	s.storage.On("Ping", s.ctx).Return(nil)
	assert.NilError(s.T(), s.svc.Health(s.ctx))
}

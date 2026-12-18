package resultService

import (
	"context"
	"testing"

	"github.com/Shakirullah01/OnlineExam/internal/services/resultService/mocks"
	"github.com/stretchr/testify/suite"
)

type ResultServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.ResultStorage
	cache   *mocks.Cache
	events  *mocks.EventPublisher
	svc     *ResultService
}

func (s *ResultServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewResultStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.events = mocks.NewEventPublisher(s.T())
	s.svc = NewResultService(s.storage, s.cache, s.events, "result.calculated")
}

func TestResultServiceSuite(t *testing.T) {
	suite.Run(t, new(ResultServiceSuite))
}

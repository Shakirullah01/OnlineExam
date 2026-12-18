package examService

import (
	"context"
	"testing"

	"github.com/Shakirullah01/OnlineExam/internal/services/examService/mocks"
	"github.com/stretchr/testify/suite"
)

type ExamServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.ExamStorage
	cache   *mocks.Cache
	events  *mocks.EventPublisher
	svc     *ExamService
}

func (s *ExamServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewExamStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.events = mocks.NewEventPublisher(s.T())
	s.svc = NewExamService(s.storage, s.cache, s.events, nil, "exam.created", "exam.submitted")
}

func TestExamServiceSuite(t *testing.T) {
	suite.Run(t, new(ExamServiceSuite))
}

package exam_service_api

import (
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/examService"
)

type ExamServiceAPI struct {
	exam_api.UnimplementedExamServiceServer
	examService *examService.ExamService
}

func NewExamServiceAPI(examService *examService.ExamService) *ExamServiceAPI {
	return &ExamServiceAPI{examService: examService}
}

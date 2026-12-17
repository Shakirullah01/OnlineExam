package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/internal/api/exam_service_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/examService"
)

func InitExamServiceAPI(svc *examService.ExamService) *exam_service_api.ExamServiceAPI {
	return exam_service_api.NewExamServiceAPI(svc)
}

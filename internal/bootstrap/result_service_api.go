package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/internal/api/result_service_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultService"
)

func InitResultServiceAPI(svc *resultService.ResultService) *result_service_api.ResultServiceAPI {
	return result_service_api.NewResultServiceAPI(svc)
}

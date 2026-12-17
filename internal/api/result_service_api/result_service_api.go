package result_service_api

import (
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultService"
)

type ResultServiceAPI struct {
	result_api.UnimplementedResultServer
	resultService *resultService.ResultService
}

func NewResultServiceAPI(resultService *resultService.ResultService) *ResultServiceAPI {
	return &ResultServiceAPI{resultService: resultService}
}

package result_service_api

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultService"
)

func (a *ResultServiceAPI) GetResult(ctx context.Context, req *result_api.GetResultRequest) (*result_api.GetResultResponse, error) {
	r, err := a.resultService.Get(ctx, req.AttemptId)
	if errors.Is(err, resultService.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if err != nil {
		return nil, err
	}
	return &result_api.GetResultResponse{Result: toItem(r)}, nil
}

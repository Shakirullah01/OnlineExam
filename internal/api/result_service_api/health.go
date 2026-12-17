package result_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func (a *ResultServiceAPI) Health(ctx context.Context, _ *result_api.HealthRequest) (*result_api.HealthResponse, error) {
	if err := a.resultService.Health(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "db down")
	}
	return &result_api.HealthResponse{Status: "ok"}, nil
}

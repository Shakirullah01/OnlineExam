package exam_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
)

func (a *ExamServiceAPI) Health(ctx context.Context, _ *exam_api.HealthRequest) (*exam_api.HealthResponse, error) {
	if err := a.examService.Health(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "db down")
	}
	return &exam_api.HealthResponse{Status: "ok"}, nil
}

package result_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func (a *ResultServiceAPI) ListResults(ctx context.Context, req *result_api.ListResultsRequest) (*result_api.ListResultsResponse, error) {
	list, err := a.resultService.List(ctx, req.StudentId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	out := &result_api.ListResultsResponse{}
	for _, r := range list {
		out.Results = append(out.Results, toItem(r))
	}
	return out, nil
}

func toItem(r models.Result) *result_api.ResultItem {
	return &result_api.ResultItem{
		AttemptId: r.AttemptID, ExamId: r.ExamID, StudentId: r.StudentID, Title: r.Title,
		CorrectCount: int32(r.CorrectCount), TotalQuestions: int32(r.TotalQuestions), Percentage: int32(r.Percentage),
	}
}

package result_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func (a *ResultServiceAPI) CalculateResult(ctx context.Context, req *result_api.CalculateRequest) (*result_api.CalculateResponse, error) {
	var answers []models.CheckedAnswer
	for _, ans := range req.Answers {
		answers = append(answers, models.CheckedAnswer{Selected: int(ans.SelectedOption), Correct: int(ans.CorrectOption)})
	}
	correct, total, pct, err := a.resultService.Calculate(ctx, req.AttemptId, req.ExamId, req.StudentId, answers)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &result_api.CalculateResponse{
		CorrectCount: int32(correct), TotalQuestions: int32(total), Percentage: int32(pct),
	}, nil
}

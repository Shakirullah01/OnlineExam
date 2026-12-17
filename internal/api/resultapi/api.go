package resultapi

import (
	"context"
	"errors"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultservice"
)

type resultService interface {
	Health(ctx context.Context) error
	Calculate(ctx context.Context, attemptID, examID, studentID int64, answers []models.CheckedAnswer) (int, int, int, error)
	List(ctx context.Context, studentID int64) ([]models.ResultView, error)
	Get(ctx context.Context, attemptID int64) (models.ResultView, error)
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, submittedAt time.Time) error
}

type API struct {
	result_api.UnimplementedResultServer
	service resultService
}

func New(service resultService) *API {
	return &API{service: service}
}

func (a *API) Health(ctx context.Context, _ *result_api.HealthRequest) (*result_api.HealthResponse, error) {
	if err := a.service.Health(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "database is down")
	}
	return &result_api.HealthResponse{Status: "ok"}, nil
}

func (a *API) CalculateResult(ctx context.Context, req *result_api.CalculateRequest) (*result_api.CalculateResponse, error) {
	answers := make([]models.CheckedAnswer, 0, len(req.GetAnswers()))
	for _, ans := range req.GetAnswers() {
		answers = append(answers, models.CheckedAnswer{
			Selected: int(ans.GetSelectedOption()),
			Correct:  int(ans.GetCorrectOption()),
		})
	}
	correct, total, percentage, err := a.service.Calculate(ctx, req.GetAttemptId(), req.GetExamId(), req.GetStudentId(), answers)
	if err != nil {
		msg := err.Error()
		if msg == "attempt, exam, student, and answers are required" || msg == "options must be 1, 2, 3, or 4" {
			return nil, status.Error(codes.InvalidArgument, msg)
		}
		log.Println(err)
		return nil, status.Error(codes.Internal, "could not save result")
	}
	return &result_api.CalculateResponse{
		CorrectCount: int32(correct), TotalQuestions: int32(total), Percentage: int32(percentage),
	}, nil
}

func (a *API) ListResults(ctx context.Context, req *result_api.ListResultsRequest) (*result_api.ListResultsResponse, error) {
	list, err := a.service.List(ctx, req.GetStudentId())
	if err != nil {
		if err.Error() == "student_id must be a positive number" {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "could not load results")
	}
	out := &result_api.ListResultsResponse{}
	for _, item := range list {
		out.Results = append(out.Results, toItem(item))
	}
	return out, nil
}

func (a *API) GetResult(ctx context.Context, req *result_api.GetResultRequest) (*result_api.GetResultResponse, error) {
	view, err := a.service.Get(ctx, req.GetAttemptId())
	if errors.Is(err, resultservice.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "result not found")
	}
	if err != nil {
		if err.Error() == "attempt id must be a positive number" {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "could not load result")
	}
	return &result_api.GetResultResponse{Result: toItem(view)}, nil
}

func toItem(v models.ResultView) *result_api.ResultItem {
	return &result_api.ResultItem{
		AttemptId: v.AttemptID, ExamId: v.ExamID, StudentId: v.StudentID, Title: v.Title,
		CorrectCount: int32(v.CorrectCount), TotalQuestions: int32(v.TotalQuestions), Percentage: int32(v.Percentage),
	}
}

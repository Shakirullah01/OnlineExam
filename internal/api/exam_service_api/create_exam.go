package exam_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
)

func (a *ExamServiceAPI) CreateExam(ctx context.Context, req *exam_api.CreateExamRequest) (*exam_api.CreateExamResponse, error) {
	in := models.ExamInput{Title: req.Title, TeacherID: req.TeacherId, DurationMinutes: int(req.DurationMinutes)}
	for _, q := range req.Questions {
		in.Questions = append(in.Questions, models.QuestionInput{
			Body: q.Body, CorrectOption: int(q.CorrectOption), Options: q.Options,
		})
	}
	id, err := a.examService.CreateExam(ctx, in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &exam_api.CreateExamResponse{Id: id, Title: req.Title, QuestionCount: int32(len(req.Questions))}, nil
}

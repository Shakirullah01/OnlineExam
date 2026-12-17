package exam_service_api

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/examService"
)

func (a *ExamServiceAPI) StartAttempt(ctx context.Context, req *exam_api.StartAttemptRequest) (*exam_api.StartAttemptResponse, error) {
	res, err := a.examService.StartAttempt(ctx, req.ExamId, req.StudentId)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &exam_api.StartAttemptResponse{AttemptId: res.ID, ExamId: res.ExamID, Title: res.Title}
	for _, q := range res.Questions {
		qv := &exam_api.QuestionView{Id: q.ID, Body: q.Body}
		for _, o := range q.Options {
			qv.Options = append(qv.Options, &exam_api.OptionView{Number: int32(o.Number), Body: o.Body})
		}
		out.Questions = append(out.Questions, qv)
	}
	return out, nil
}

func mapErr(err error) error {
	if errors.Is(err, examService.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	if errors.Is(err, examService.ErrConflict) {
		return status.Error(codes.AlreadyExists, err.Error())
	}
	return status.Error(codes.InvalidArgument, err.Error())
}

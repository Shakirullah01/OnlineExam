package examapi

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
	"github.com/Shakirullah01/OnlineExam/internal/services/examservice"
)

type examService interface {
	Health(ctx context.Context) error
	CreateExam(ctx context.Context, in models.CreateExamInput) (models.ExamCreated, error)
	ListExams(ctx context.Context) ([]models.ExamListItem, error)
	StartAttempt(ctx context.Context, examID, studentID int64) (models.StartResult, error)
	SubmitAttempt(ctx context.Context, attemptID int64, answers []models.AnswerInput) (models.GradeResult, error)
}

type API struct {
	exam_api.UnimplementedExamServiceServer
	service examService
}

func New(service examService) *API {
	return &API{service: service}
}

func (a *API) Health(ctx context.Context, _ *exam_api.HealthRequest) (*exam_api.HealthResponse, error) {
	if err := a.service.Health(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "database is down")
	}
	return &exam_api.HealthResponse{Status: "ok"}, nil
}

func (a *API) ListExams(ctx context.Context, _ *exam_api.ListExamsRequest) (*exam_api.ListExamsResponse, error) {
	list, err := a.service.ListExams(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not load exams")
	}
	out := &exam_api.ListExamsResponse{}
	for _, item := range list {
		out.Exams = append(out.Exams, &exam_api.ExamListItem{
			Id: item.ID, Title: item.Title, TeacherId: item.TeacherID, DurationMinutes: int32(item.DurationMinutes),
		})
	}
	return out, nil
}

func (a *API) CreateExam(ctx context.Context, req *exam_api.CreateExamRequest) (*exam_api.CreateExamResponse, error) {
	in := models.CreateExamInput{
		Title: req.GetTitle(), TeacherID: req.GetTeacherId(), DurationMinutes: int(req.GetDurationMinutes()),
	}
	for _, q := range req.GetQuestions() {
		in.Questions = append(in.Questions, models.QuestionInput{
			Body: q.GetBody(), CorrectOption: int(q.GetCorrectOption()), Options: q.GetOptions(),
		})
	}
	created, err := a.service.CreateExam(ctx, in)
	if err != nil {
		msg := err.Error()
		switch msg {
		case "title is required", "teacher_id must be a positive number", "duration_minutes must be greater than 0",
			"exam needs at least one question", "question text is required", "correct_option must be 1, 2, 3, or 4",
			"each question needs exactly 4 options", "option text is required":
			return nil, status.Error(codes.InvalidArgument, msg)
		}
		return nil, status.Error(codes.Internal, "could not save exam")
	}
	return &exam_api.CreateExamResponse{
		Id: created.ID, Title: created.Title, QuestionCount: int32(created.QuestionCount),
	}, nil
}

func (a *API) StartAttempt(ctx context.Context, req *exam_api.StartAttemptRequest) (*exam_api.StartAttemptResponse, error) {
	res, err := a.service.StartAttempt(ctx, req.GetExamId(), req.GetStudentId())
	if errors.Is(err, examservice.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "exam not found")
	}
	if errors.Is(err, examservice.ErrConflict) {
		return nil, status.Error(codes.AlreadyExists, "this student already took this exam")
	}
	if err != nil {
		msg := err.Error()
		if msg == "student_id must be a positive number" || msg == "exam id must be a positive number" {
			return nil, status.Error(codes.InvalidArgument, msg)
		}
		return nil, status.Error(codes.Internal, "could not start exam")
	}
	out := &exam_api.StartAttemptResponse{
		AttemptId: res.AttemptID, ExamId: res.ExamID, Title: res.Title,
	}
	for _, q := range res.Questions {
		qv := &exam_api.QuestionView{Id: q.ID, Body: q.Body}
		for _, o := range q.Options {
			qv.Options = append(qv.Options, &exam_api.OptionView{Number: int32(o.Number), Body: o.Body})
		}
		out.Questions = append(out.Questions, qv)
	}
	return out, nil
}

func (a *API) SubmitAttempt(ctx context.Context, req *exam_api.SubmitAttemptRequest) (*exam_api.SubmitAttemptResponse, error) {
	answers := make([]models.AnswerInput, 0, len(req.GetAnswers()))
	for _, ans := range req.GetAnswers() {
		answers = append(answers, models.AnswerInput{
			QuestionID: ans.GetQuestionId(), SelectedOption: int(ans.GetSelectedOption()),
		})
	}
	res, err := a.service.SubmitAttempt(ctx, req.GetAttemptId(), answers)
	if errors.Is(err, examservice.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "attempt not found")
	}
	if errors.Is(err, examservice.ErrConflict) {
		return nil, status.Error(codes.AlreadyExists, "this exam was already submitted")
	}
	if errors.Is(err, examservice.ErrGradeFailed) {
		return nil, status.Error(codes.Unavailable, "could not grade the exam")
	}
	if err != nil {
		msg := err.Error()
		if msg == "answer every question once" || msg == "question is not part of this exam" || msg == "selected_option must be 1, 2, 3, or 4" || msg == "attempt id must be a positive number" {
			return nil, status.Error(codes.InvalidArgument, msg)
		}
		return nil, status.Error(codes.Internal, "could not submit exam")
	}
	return &exam_api.SubmitAttemptResponse{
		AttemptId: res.AttemptID, CorrectCount: res.CorrectCount,
		TotalQuestions: res.TotalQuestions, Percentage: res.Percentage,
	}, nil
}

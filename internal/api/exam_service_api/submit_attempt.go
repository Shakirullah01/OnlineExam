package exam_service_api

import (
	"context"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
)

func (a *ExamServiceAPI) SubmitAttempt(ctx context.Context, req *exam_api.SubmitAttemptRequest) (*exam_api.SubmitAttemptResponse, error) {
	var answers []models.Answer
	for _, ans := range req.Answers {
		answers = append(answers, models.Answer{QuestionID: ans.QuestionId, SelectedOption: int(ans.SelectedOption)})
	}
	res, err := a.examService.SubmitAttempt(ctx, req.AttemptId, answers)
	if err != nil {
		return nil, mapErr(err)
	}
	return &exam_api.SubmitAttemptResponse{
		AttemptId: res.AttemptID, CorrectCount: res.CorrectCount,
		TotalQuestions: res.TotalQuestions, Percentage: res.Percentage,
	}, nil
}

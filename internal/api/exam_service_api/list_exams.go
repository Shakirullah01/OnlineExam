package exam_service_api

import (
	"context"

	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
)

func (a *ExamServiceAPI) ListExams(ctx context.Context, _ *exam_api.ListExamsRequest) (*exam_api.ListExamsResponse, error) {
	list, err := a.examService.ListExams(ctx)
	if err != nil {
		return nil, err
	}
	out := &exam_api.ListExamsResponse{}
	for _, e := range list {
		out.Exams = append(out.Exams, &exam_api.ExamListItem{
			Id: e.ID, Title: e.Title, TeacherId: e.TeacherID, DurationMinutes: int32(e.DurationMinutes),
		})
	}
	return out, nil
}

package main

import (
	"context"
	"encoding/json"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Shakirullah01/OnlineExam/result-service/resultpb"
)

type checkedAnswer struct {
	Selected int
	Correct  int
}

func grade(answers []checkedAnswer) (correct, total, percentage int) {
	total = len(answers)
	for _, answer := range answers {
		if answer.Selected == answer.Correct {
			correct++
		}
	}
	if total == 0 {
		return 0, 0, 0
	}
	percentage = correct * 100 / total
	return correct, total, percentage
}

func (a *app) CalculateResult(ctx context.Context, req *resultpb.CalculateRequest) (*resultpb.CalculateResponse, error) {
	if req.GetAttemptId() <= 0 || req.GetExamId() <= 0 || req.GetStudentId() <= 0 || len(req.GetAnswers()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "attempt, exam, student, and answers are required")
	}

	answers := make([]checkedAnswer, 0, len(req.GetAnswers()))
	for _, answer := range req.GetAnswers() {
		if answer.GetSelectedOption() < 1 || answer.GetSelectedOption() > 4 || answer.GetCorrectOption() < 1 || answer.GetCorrectOption() > 4 {
			return nil, status.Error(codes.InvalidArgument, "options must be 1, 2, 3, or 4")
		}
		answers = append(answers, checkedAnswer{
			Selected: int(answer.GetSelectedOption()),
			Correct:  int(answer.GetCorrectOption()),
		})
	}

	correct, total, percentage := grade(answers)
	_, err := a.db.Exec(ctx,
		`INSERT INTO results (attempt_id, exam_id, student_id, correct_count, total_questions, percentage)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (attempt_id) DO NOTHING`,
		req.GetAttemptId(), req.GetExamId(), req.GetStudentId(), correct, total, percentage,
	)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "could not save result")
	}

	err = a.db.QueryRow(ctx,
		`SELECT correct_count, total_questions, percentage
		 FROM results
		 WHERE attempt_id = $1`,
		req.GetAttemptId(),
	).Scan(&correct, &total, &percentage)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "could not save result")
	}

	var title string
	_ = a.db.QueryRow(ctx, `SELECT title FROM exam_refs WHERE exam_id = $1`, req.GetExamId()).Scan(&title)
	view := resultView{
		AttemptID:      req.GetAttemptId(),
		ExamID:         req.GetExamId(),
		StudentID:      req.GetStudentId(),
		Title:          title,
		CorrectCount:   correct,
		TotalQuestions: total,
		Percentage:     percentage,
	}
	if body, err := json.Marshal(view); err == nil {
		if err := a.cache.Set(ctx, resultKey(req.GetAttemptId()), body, 0).Err(); err != nil {
			log.Println(err)
		}
	}

	a.publish(ctx, "result.calculated", map[string]any{"attempt_id": req.GetAttemptId()})

	return &resultpb.CalculateResponse{
		CorrectCount:   int32(correct),
		TotalQuestions: int32(total),
		Percentage:     int32(percentage),
	}, nil
}

package models

import "time"

type QuestionInput struct {
	Body          string
	CorrectOption int
	Options       []string
}

type CreateExamInput struct {
	Title           string
	TeacherID       int64
	DurationMinutes int
	Questions       []QuestionInput
}

type ExamCreated struct {
	ID            int64
	Title         string
	QuestionCount int
}

type ExamListItem struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	TeacherID       int64  `json:"teacher_id"`
	DurationMinutes int    `json:"duration_minutes"`
}

type OptionView struct {
	Number int    `json:"number"`
	Body   string `json:"body"`
}

type QuestionView struct {
	ID      int64        `json:"id"`
	Body    string       `json:"body"`
	Options []OptionView `json:"options"`
}

type StartResult struct {
	AttemptID int64
	ExamID    int64
	Title     string
	Questions []QuestionView
}

type AnswerInput struct {
	QuestionID     int64
	SelectedOption int
}

type GradeResult struct {
	AttemptID      int64
	CorrectCount   int32
	TotalQuestions int32
	Percentage     int32
}

type ResultView struct {
	AttemptID      int64  `json:"attempt_id"`
	ExamID         int64  `json:"exam_id"`
	StudentID      int64  `json:"student_id"`
	Title          string `json:"title"`
	CorrectCount   int    `json:"correct_count"`
	TotalQuestions int    `json:"total_questions"`
	Percentage     int    `json:"percentage"`
}

type CheckedAnswer struct {
	Selected int
	Correct  int
}

type ExamRefEvent struct {
	ExamID    int64  `json:"exam_id"`
	Title     string `json:"title"`
	TeacherID int64  `json:"teacher_id"`
}

type SubmissionEvent struct {
	AttemptID   int64     `json:"attempt_id"`
	ExamID      int64     `json:"exam_id"`
	StudentID   int64     `json:"student_id"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type ResultEvent struct {
	AttemptID int64 `json:"attempt_id"`
}

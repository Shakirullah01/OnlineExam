package models

import "time"

type Exam struct {
	ID              int64
	Title           string
	TeacherID       int64
	DurationMinutes int
}

type QuestionInput struct {
	Body          string
	CorrectOption int
	Options       []string
}

type ExamInput struct {
	Title           string
	TeacherID       int64
	DurationMinutes int
	Questions       []QuestionInput
}

type Option struct {
	Number int
	Body   string
}

type Question struct {
	ID      int64
	Body    string
	Options []Option
}

type Attempt struct {
	ID        int64
	ExamID    int64
	Title     string
	Questions []Question
}

type Answer struct {
	QuestionID     int64
	SelectedOption int
}

type Grade struct {
	AttemptID      int64
	CorrectCount   int32
	TotalQuestions int32
	Percentage     int32
}

type CheckedAnswer struct {
	Selected int
	Correct  int
}

type Result struct {
	AttemptID      int64
	ExamID         int64
	StudentID      int64
	Title          string
	CorrectCount   int
	TotalQuestions int
	Percentage     int
}

type ExamCreatedEvent struct {
	ExamID    int64  `json:"exam_id"`
	Title     string `json:"title"`
	TeacherID int64  `json:"teacher_id"`
}

type ExamSubmittedEvent struct {
	AttemptID   int64     `json:"attempt_id"`
	ExamID      int64     `json:"exam_id"`
	StudentID   int64     `json:"student_id"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type ResultCalculatedEvent struct {
	AttemptID int64 `json:"attempt_id"`
}

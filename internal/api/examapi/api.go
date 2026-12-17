package examapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/services/examservice"
)

type examService interface {
	Health(ctx context.Context) error
	CreateExam(ctx context.Context, in models.CreateExamInput) (models.ExamCreated, error)
	ListExams(ctx context.Context) ([]byte, error)
	StartAttempt(ctx context.Context, examID, studentID int64) (models.StartResult, error)
	SubmitAttempt(ctx context.Context, attemptID int64, answers []models.AnswerInput) (models.GradeResult, error)
}

type API struct {
	service examService
}

func New(service examService) *API {
	return &API{service: service}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /exams", a.listExams)
	mux.HandleFunc("POST /exams", a.createExam)
	mux.HandleFunc("POST /exams/{id}/start", a.startAttempt)
	mux.HandleFunc("POST /attempts/{id}/submit", a.submitAttempt)
	return cors(mux)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.service.Health(r.Context()); err != nil {
		http.Error(w, "database is down", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}

func (a *API) createExam(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title           string `json:"title"`
		TeacherID       int64  `json:"teacher_id"`
		DurationMinutes int    `json:"duration_minutes"`
		Questions       []struct {
			Body          string   `json:"body"`
			CorrectOption int      `json:"correct_option"`
			Options       []string `json:"options"`
		} `json:"questions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	in := models.CreateExamInput{
		Title: req.Title, TeacherID: req.TeacherID, DurationMinutes: req.DurationMinutes,
	}
	for _, q := range req.Questions {
		in.Questions = append(in.Questions, models.QuestionInput{
			Body: q.Body, CorrectOption: q.CorrectOption, Options: q.Options,
		})
	}
	created, err := a.service.CreateExam(r.Context(), in)
	if err != nil {
		msg := err.Error()
		switch msg {
		case "title is required", "teacher_id must be a positive number", "duration_minutes must be greater than 0",
			"exam needs at least one question", "question text is required", "correct_option must be 1, 2, 3, or 4",
			"each question needs exactly 4 options", "option text is required":
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		fail(w, err, "could not save exam")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": created.ID, "title": created.Title, "question_count": created.QuestionCount,
	})
}

func (a *API) listExams(w http.ResponseWriter, r *http.Request) {
	body, err := a.service.ListExams(r.Context())
	if err != nil {
		fail(w, err, "could not load exams")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func (a *API) startAttempt(w http.ResponseWriter, r *http.Request) {
	examID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || examID <= 0 {
		http.Error(w, "exam id must be a positive number", http.StatusBadRequest)
		return
	}
	var req struct {
		StudentID int64 `json:"student_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	res, err := a.service.StartAttempt(r.Context(), examID, req.StudentID)
	if errors.Is(err, examservice.ErrNotFound) {
		http.Error(w, "exam not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, examservice.ErrConflict) {
		http.Error(w, "this student already took this exam", http.StatusConflict)
		return
	}
	if err != nil {
		if err.Error() == "student_id must be a positive number" || err.Error() == "exam id must be a positive number" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fail(w, err, "could not start exam")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"attempt_id": res.AttemptID, "exam_id": res.ExamID, "title": res.Title, "questions": res.Questions,
	})
}

func (a *API) submitAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || attemptID <= 0 {
		http.Error(w, "attempt id must be a positive number", http.StatusBadRequest)
		return
	}
	var req struct {
		Answers []struct {
			QuestionID     int64 `json:"question_id"`
			SelectedOption int   `json:"selected_option"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	answers := make([]models.AnswerInput, 0, len(req.Answers))
	for _, ans := range req.Answers {
		answers = append(answers, models.AnswerInput{QuestionID: ans.QuestionID, SelectedOption: ans.SelectedOption})
	}

	res, err := a.service.SubmitAttempt(r.Context(), attemptID, answers)
	if errors.Is(err, examservice.ErrNotFound) {
		http.Error(w, "attempt not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, examservice.ErrConflict) {
		http.Error(w, "this exam was already submitted", http.StatusConflict)
		return
	}
	if errors.Is(err, examservice.ErrGradeFailed) {
		log.Println(err)
		http.Error(w, "could not grade the exam", http.StatusBadGateway)
		return
	}
	if err != nil {
		msg := err.Error()
		if msg == "answer every question once" || msg == "question is not part of this exam" || msg == "selected_option must be 1, 2, 3, or 4" || msg == "attempt id must be a positive number" {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		fail(w, err, "could not submit exam")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"attempt_id": res.AttemptID, "correct_count": res.CorrectCount,
		"total_questions": res.TotalQuestions, "percentage": res.Percentage,
	})
}

func fail(w http.ResponseWriter, err error, msg string) {
	log.Println(err)
	http.Error(w, msg, http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}

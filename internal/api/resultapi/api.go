package resultapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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
	Get(ctx context.Context, attemptID int64) ([]byte, error)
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

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /results", a.listResults)
	mux.HandleFunc("GET /results/{id}", a.getResult)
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

func (a *API) listResults(w http.ResponseWriter, r *http.Request) {
	studentID, err := strconv.ParseInt(r.URL.Query().Get("student_id"), 10, 64)
	if err != nil || studentID <= 0 {
		http.Error(w, "student_id must be a positive number", http.StatusBadRequest)
		return
	}
	list, err := a.service.List(r.Context(), studentID)
	if err != nil {
		fail(w, err, "could not load results")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *API) getResult(w http.ResponseWriter, r *http.Request) {
	attemptID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || attemptID <= 0 {
		http.Error(w, "attempt id must be a positive number", http.StatusBadRequest)
		return
	}
	body, err := a.service.Get(r.Context(), attemptID)
	if errors.Is(err, resultservice.ErrNotFound) {
		http.Error(w, "result not found", http.StatusNotFound)
		return
	}
	if err != nil {
		fail(w, err, "could not load result")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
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

func fail(w http.ResponseWriter, err error, msg string) {
	log.Println(err)
	http.Error(w, msg, http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}

package examservice

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Shakirullah01/OnlineExam/internal/models"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/producer"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

type Storage interface {
	Ping(ctx context.Context) error
	CreateExam(ctx context.Context, in models.CreateExamInput) (int64, error)
	ListExams(ctx context.Context) ([]models.ExamListItem, error)
	GetExamTitle(ctx context.Context, examID int64) (string, error)
	GetOrCreateAttempt(ctx context.Context, examID, studentID int64) (int64, string, error)
	LoadQuestions(ctx context.Context, examID int64) ([]models.QuestionView, error)
	GetAttempt(ctx context.Context, attemptID int64) (int64, int64, string, error)
	LoadAnswerKey(ctx context.Context, examID int64) ([]int64, map[int64]int, error)
	SubmitAttempt(ctx context.Context, attemptID int64, answers []models.AnswerInput, afterSave func(context.Context) error) error
	MarkGraded(ctx context.Context, attemptID int64) (bool, error)
}

type ExamService struct {
	storage            Storage
	cache              *redis.Client
	events             *producer.Producer
	grader             result_api.ResultClient
	examCreatedTopic   string
	examSubmittedTopic string
}

func New(storage Storage, cache *redis.Client, events *producer.Producer, grader result_api.ResultClient, examCreatedTopic, examSubmittedTopic string) *ExamService {
	return &ExamService{
		storage:            storage,
		cache:              cache,
		events:             events,
		grader:             grader,
		examCreatedTopic:   examCreatedTopic,
		examSubmittedTopic: examSubmittedTopic,
	}
}

func (s *ExamService) Health(ctx context.Context) error {
	return s.storage.Ping(ctx)
}

func (s *ExamService) CreateExam(ctx context.Context, in models.CreateExamInput) (models.ExamCreated, error) {
	in.Title = strings.TrimSpace(in.Title)
	if err := validateExam(in); err != nil {
		return models.ExamCreated{}, err
	}
	for i := range in.Questions {
		in.Questions[i].Body = strings.TrimSpace(in.Questions[i].Body)
		for j := range in.Questions[i].Options {
			in.Questions[i].Options[j] = strings.TrimSpace(in.Questions[i].Options[j])
		}
	}

	id, err := s.storage.CreateExam(ctx, in)
	if err != nil {
		return models.ExamCreated{}, err
	}
	if err := s.cache.Del(ctx, "exams:all").Err(); err != nil {
		log.Println(err)
	}
	s.events.Publish(ctx, s.examCreatedTopic, map[string]any{
		"exam_id": id, "title": in.Title, "teacher_id": in.TeacherID,
	})
	return models.ExamCreated{ID: id, Title: in.Title, QuestionCount: len(in.Questions)}, nil
}

func (s *ExamService) ListExams(ctx context.Context) ([]models.ExamListItem, error) {
	cached, err := s.cache.Get(ctx, "exams:all").Bytes()
	if err == nil {
		list := []models.ExamListItem{}
		if err := json.Unmarshal(cached, &list); err == nil {
			return list, nil
		}
	}
	if err != nil && err != redis.Nil {
		log.Println(err)
	}

	list, err := s.storage.ListExams(ctx)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(list)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, "exams:all", body, 0).Err(); err != nil {
		log.Println(err)
	}
	return list, nil
}

func (s *ExamService) StartAttempt(ctx context.Context, examID, studentID int64) (models.StartResult, error) {
	if examID <= 0 {
		return models.StartResult{}, errors.New("exam id must be a positive number")
	}
	if studentID <= 0 {
		return models.StartResult{}, errors.New("student_id must be a positive number")
	}

	title, err := s.storage.GetExamTitle(ctx, examID)
	if errors.Is(err, examstorage.ErrNotFound) {
		return models.StartResult{}, ErrNotFound
	}
	if err != nil {
		return models.StartResult{}, err
	}

	attemptID, status, err := s.storage.GetOrCreateAttempt(ctx, examID, studentID)
	if err != nil {
		return models.StartResult{}, err
	}
	if status != "started" {
		return models.StartResult{}, ErrConflict
	}

	questions, err := s.storage.LoadQuestions(ctx, examID)
	if err != nil {
		return models.StartResult{}, err
	}
	return models.StartResult{AttemptID: attemptID, ExamID: examID, Title: title, Questions: questions}, nil
}

func (s *ExamService) SubmitAttempt(ctx context.Context, attemptID int64, answers []models.AnswerInput) (models.GradeResult, error) {
	if attemptID <= 0 {
		return models.GradeResult{}, errors.New("attempt id must be a positive number")
	}

	examID, studentID, status, err := s.storage.GetAttempt(ctx, attemptID)
	if errors.Is(err, examstorage.ErrNotFound) {
		return models.GradeResult{}, ErrNotFound
	}
	if err != nil {
		return models.GradeResult{}, err
	}
	if status != "started" {
		return models.GradeResult{}, ErrConflict
	}

	questionIDs, answerKey, err := s.storage.LoadAnswerKey(ctx, examID)
	if err != nil {
		return models.GradeResult{}, err
	}
	if err := validateAnswers(questionIDs, answers); err != nil {
		return models.GradeResult{}, err
	}

	var graded *result_api.CalculateResponse
	err = s.storage.SubmitAttempt(ctx, attemptID, answers, func(ctx context.Context) error {
		grpcAnswers := make([]*result_api.Answer, 0, len(answers))
		for _, a := range answers {
			grpcAnswers = append(grpcAnswers, &result_api.Answer{
				SelectedOption: int32(a.SelectedOption),
				CorrectOption:  int32(answerKey[a.QuestionID]),
			})
		}
		var gerr error
		graded, gerr = s.grader.CalculateResult(ctx, &result_api.CalculateRequest{
			AttemptId: attemptID,
			ExamId:    examID,
			StudentId: studentID,
			Answers:   grpcAnswers,
		})
		if gerr != nil {
			return ErrGradeFailed
		}
		return nil
	})
	if errors.Is(err, examstorage.ErrConflict) {
		return models.GradeResult{}, ErrConflict
	}
	if err != nil {
		return models.GradeResult{}, err
	}

	s.events.Publish(ctx, s.examSubmittedTopic, map[string]any{
		"attempt_id":   attemptID,
		"exam_id":      examID,
		"student_id":   studentID,
		"submitted_at": time.Now().UTC().Format(time.RFC3339),
	})

	return models.GradeResult{
		AttemptID:      attemptID,
		CorrectCount:   graded.GetCorrectCount(),
		TotalQuestions: graded.GetTotalQuestions(),
		Percentage:     graded.GetPercentage(),
	}, nil
}

func (s *ExamService) MarkGraded(ctx context.Context, attemptID int64) error {
	for i := 0; i < 10; i++ {
		ok, err := s.storage.MarkGraded(ctx, attemptID)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func validateExam(in models.CreateExamInput) error {
	if in.Title == "" {
		return errors.New("title is required")
	}
	if in.TeacherID <= 0 {
		return errors.New("teacher_id must be a positive number")
	}
	if in.DurationMinutes <= 0 {
		return errors.New("duration_minutes must be greater than 0")
	}
	if len(in.Questions) == 0 {
		return errors.New("exam needs at least one question")
	}
	for _, q := range in.Questions {
		if strings.TrimSpace(q.Body) == "" {
			return errors.New("question text is required")
		}
		if q.CorrectOption < 1 || q.CorrectOption > 4 {
			return errors.New("correct_option must be 1, 2, 3, or 4")
		}
		if len(q.Options) != 4 {
			return errors.New("each question needs exactly 4 options")
		}
		for _, o := range q.Options {
			if strings.TrimSpace(o) == "" {
				return errors.New("option text is required")
			}
		}
	}
	return nil
}

func validateAnswers(questionIDs []int64, answers []models.AnswerInput) error {
	if len(answers) != len(questionIDs) {
		return errors.New("answer every question once")
	}
	allowed := map[int64]bool{}
	for _, id := range questionIDs {
		allowed[id] = true
	}
	seen := map[int64]bool{}
	for _, a := range answers {
		if !allowed[a.QuestionID] {
			return errors.New("question is not part of this exam")
		}
		if seen[a.QuestionID] {
			return errors.New("answer every question once")
		}
		seen[a.QuestionID] = true
		if a.SelectedOption < 1 || a.SelectedOption > 4 {
			return errors.New("selected_option must be 1, 2, 3, or 4")
		}
	}
	return nil
}

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrGradeFailed = errors.New("could not grade the exam")

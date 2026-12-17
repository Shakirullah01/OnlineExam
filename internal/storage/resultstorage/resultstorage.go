package resultstorage

import (
	"context"
	"embed"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

//go:embed schema.sql
var schemaFile embed.FS

type Storage struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Storage, error) {
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		return nil, err
	}
	s := &Storage{db: db}
	if err := s.createTables(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Storage) createTables(ctx context.Context) error {
	raw, err := schemaFile.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	for _, part := range strings.Split(string(raw), ";") {
		stmt := strings.TrimSpace(part)
		if stmt == "" {
			continue
		}
		if _, err := s.db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Storage) Ping(ctx context.Context) error {
	return s.db.Ping(ctx)
}

func (s *Storage) SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO exam_refs (exam_id, title, teacher_id) VALUES ($1, $2, $3)
		 ON CONFLICT (exam_id) DO UPDATE SET title = EXCLUDED.title, teacher_id = EXCLUDED.teacher_id`,
		examID, title, teacherID,
	)
	return err
}

func (s *Storage) SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, submittedAt time.Time) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO submission_log (attempt_id, exam_id, student_id, submitted_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (attempt_id) DO NOTHING`,
		attemptID, examID, studentID, submittedAt,
	)
	return err
}

func (s *Storage) SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, percentage int) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO results (attempt_id, exam_id, student_id, correct_count, total_questions, percentage)
		 VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (attempt_id) DO NOTHING`,
		attemptID, examID, studentID, correct, total, percentage,
	)
	return err
}

func (s *Storage) GetScore(ctx context.Context, attemptID int64) (correct, total, percentage int, err error) {
	err = s.db.QueryRow(ctx,
		`SELECT correct_count, total_questions, percentage FROM results WHERE attempt_id = $1`,
		attemptID,
	).Scan(&correct, &total, &percentage)
	return
}

func (s *Storage) GetExamTitle(ctx context.Context, examID int64) string {
	var title string
	_ = s.db.QueryRow(ctx, `SELECT title FROM exam_refs WHERE exam_id = $1`, examID).Scan(&title)
	return title
}

func (s *Storage) ListByStudent(ctx context.Context, studentID int64) ([]models.ResultView, error) {
	rows, err := s.db.Query(ctx,
		`SELECT r.attempt_id, r.exam_id, r.student_id, COALESCE(e.title, ''),
		        r.correct_count, r.total_questions, r.percentage
		 FROM results r LEFT JOIN exam_refs e ON e.exam_id = r.exam_id
		 WHERE r.student_id = $1 ORDER BY r.attempt_id`,
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.ResultView{}
	for rows.Next() {
		var v models.ResultView
		if err := rows.Scan(&v.AttemptID, &v.ExamID, &v.StudentID, &v.Title, &v.CorrectCount, &v.TotalQuestions, &v.Percentage); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (s *Storage) GetByAttempt(ctx context.Context, attemptID int64) (models.ResultView, error) {
	var v models.ResultView
	err := s.db.QueryRow(ctx,
		`SELECT r.attempt_id, r.exam_id, r.student_id, COALESCE(e.title, ''),
		        r.correct_count, r.total_questions, r.percentage
		 FROM results r LEFT JOIN exam_refs e ON e.exam_id = r.exam_id
		 WHERE r.attempt_id = $1`,
		attemptID,
	).Scan(&v.AttemptID, &v.ExamID, &v.StudentID, &v.Title, &v.CorrectCount, &v.TotalQuestions, &v.Percentage)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

var ErrNotFound = errors.New("not found")

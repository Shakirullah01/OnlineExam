package resultstorage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *Storage) SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO exam_refs (exam_id, title, teacher_id) VALUES ($1,$2,$3)
		ON CONFLICT (exam_id) DO UPDATE SET title=EXCLUDED.title, teacher_id=EXCLUDED.teacher_id`,
		examID, title, teacherID)
	return err
}

func (s *Storage) SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO submission_log (attempt_id, exam_id, student_id, submitted_at) VALUES ($1,$2,$3,$4)
		ON CONFLICT (attempt_id) DO NOTHING`, attemptID, examID, studentID, at)
	return err
}

func (s *Storage) SaveResult(ctx context.Context, attemptID, examID, studentID int64, correct, total, pct int) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO results (attempt_id, exam_id, student_id, correct_count, total_questions, percentage)
		VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (attempt_id) DO NOTHING`,
		attemptID, examID, studentID, correct, total, pct)
	return err
}

func (s *Storage) GetExamTitle(ctx context.Context, examID int64) string {
	var title string
	_ = s.db.QueryRow(ctx, `SELECT title FROM exam_refs WHERE exam_id=$1`, examID).Scan(&title)
	return title
}

func (s *Storage) ListByStudent(ctx context.Context, studentID int64) ([]models.Result, error) {
	rows, err := s.db.Query(ctx, `
		SELECT r.attempt_id, r.exam_id, r.student_id, COALESCE(e.title,''),
		       r.correct_count, r.total_questions, r.percentage
		FROM results r LEFT JOIN exam_refs e ON e.exam_id=r.exam_id
		WHERE r.student_id=$1 ORDER BY r.attempt_id`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Result
	for rows.Next() {
		var r models.Result
		if err := rows.Scan(&r.AttemptID, &r.ExamID, &r.StudentID, &r.Title, &r.CorrectCount, &r.TotalQuestions, &r.Percentage); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *Storage) GetByAttempt(ctx context.Context, attemptID int64) (models.Result, error) {
	var r models.Result
	err := s.db.QueryRow(ctx, `
		SELECT r.attempt_id, r.exam_id, r.student_id, COALESCE(e.title,''),
		       r.correct_count, r.total_questions, r.percentage
		FROM results r LEFT JOIN exam_refs e ON e.exam_id=r.exam_id
		WHERE r.attempt_id=$1`, attemptID,
	).Scan(&r.AttemptID, &r.ExamID, &r.StudentID, &r.Title, &r.CorrectCount, &r.TotalQuestions, &r.Percentage)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

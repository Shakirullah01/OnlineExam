package examstorage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *Storage) GetOrCreateAttempt(ctx context.Context, examID, studentID int64) (int64, string, error) {
	var id int64
	var status string
	err := s.db.QueryRow(ctx,
		`SELECT id, status FROM attempts WHERE exam_id=$1 AND student_id=$2`, examID, studentID,
	).Scan(&id, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.db.QueryRow(ctx,
			`INSERT INTO attempts (exam_id, student_id, status) VALUES ($1,$2,'started') RETURNING id`,
			examID, studentID,
		).Scan(&id)
		status = "started"
	}
	return id, status, err
}

func (s *Storage) GetAttempt(ctx context.Context, attemptID int64) (examID, studentID int64, status string, err error) {
	err = s.db.QueryRow(ctx,
		`SELECT exam_id, student_id, status FROM attempts WHERE id=$1`, attemptID,
	).Scan(&examID, &studentID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (s *Storage) SubmitAttempt(ctx context.Context, attemptID int64, answers []models.Answer) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, a := range answers {
		if _, err := tx.Exec(ctx,
			`INSERT INTO attempt_answers (attempt_id, question_id, selected_option) VALUES ($1,$2,$3)`,
			attemptID, a.QuestionID, a.SelectedOption,
		); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx,
		`UPDATE attempts SET status='submitted', submitted_at=now() WHERE id=$1 AND status='started'`, attemptID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrConflict
	}
	return tx.Commit(ctx)
}

func (s *Storage) MarkGraded(ctx context.Context, attemptID int64) error {
	_, err := s.db.Exec(ctx, `UPDATE attempts SET status='graded' WHERE id=$1 AND status='submitted'`, attemptID)
	return err
}

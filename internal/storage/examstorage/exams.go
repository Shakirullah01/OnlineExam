package examstorage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (s *Storage) CreateExam(ctx context.Context, in models.ExamInput) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var examID int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO exams (title, teacher_id, duration_minutes) VALUES ($1,$2,$3) RETURNING id`,
		in.Title, in.TeacherID, in.DurationMinutes,
	).Scan(&examID); err != nil {
		return 0, err
	}

	for _, q := range in.Questions {
		var qid int64
		if err := tx.QueryRow(ctx,
			`INSERT INTO questions (exam_id, body, correct_option) VALUES ($1,$2,$3) RETURNING id`,
			examID, q.Body, q.CorrectOption,
		).Scan(&qid); err != nil {
			return 0, err
		}
		for i, opt := range q.Options {
			if _, err := tx.Exec(ctx,
				`INSERT INTO options (question_id, option_number, body) VALUES ($1,$2,$3)`,
				qid, i+1, opt,
			); err != nil {
				return 0, err
			}
		}
	}
	return examID, tx.Commit(ctx)
}

func (s *Storage) ListExams(ctx context.Context) ([]models.Exam, error) {
	rows, err := s.db.Query(ctx, `SELECT id, title, teacher_id, duration_minutes FROM exams ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Exam
	for rows.Next() {
		var e models.Exam
		if err := rows.Scan(&e.ID, &e.Title, &e.TeacherID, &e.DurationMinutes); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (s *Storage) GetExamTitle(ctx context.Context, examID int64) (string, error) {
	var title string
	err := s.db.QueryRow(ctx, `SELECT title FROM exams WHERE id=$1`, examID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

func (s *Storage) LoadQuestions(ctx context.Context, examID int64) ([]models.Question, error) {
	rows, err := s.db.Query(ctx, `
		SELECT q.id, q.body, o.option_number, o.body
		FROM questions q JOIN options o ON o.question_id=q.id
		WHERE q.exam_id=$1 ORDER BY q.id, o.option_number`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var qs []models.Question
	for rows.Next() {
		var id int64
		var body, optBody string
		var num int
		if err := rows.Scan(&id, &body, &num, &optBody); err != nil {
			return nil, err
		}
		if len(qs) == 0 || qs[len(qs)-1].ID != id {
			qs = append(qs, models.Question{ID: id, Body: body})
		}
		qs[len(qs)-1].Options = append(qs[len(qs)-1].Options, models.Option{Number: num, Body: optBody})
	}
	return qs, rows.Err()
}

func (s *Storage) LoadAnswerKey(ctx context.Context, examID int64) (map[int64]int, error) {
	rows, err := s.db.Query(ctx, `SELECT id, correct_option FROM questions WHERE exam_id=$1`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	key := map[int64]int{}
	for rows.Next() {
		var id int64
		var correct int
		if err := rows.Scan(&id, &correct); err != nil {
			return nil, err
		}
		key[id] = correct
	}
	return key, rows.Err()
}

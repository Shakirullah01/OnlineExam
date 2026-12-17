package examstorage

import (
	"context"
	"embed"
	"errors"
	"strings"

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

func (s *Storage) CreateExam(ctx context.Context, in models.CreateExamInput) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var examID int64
	err = tx.QueryRow(ctx,
		`INSERT INTO exams (title, teacher_id, duration_minutes) VALUES ($1, $2, $3) RETURNING id`,
		in.Title, in.TeacherID, in.DurationMinutes,
	).Scan(&examID)
	if err != nil {
		return 0, err
	}

	for _, q := range in.Questions {
		var questionID int64
		err = tx.QueryRow(ctx,
			`INSERT INTO questions (exam_id, body, correct_option) VALUES ($1, $2, $3) RETURNING id`,
			examID, q.Body, q.CorrectOption,
		).Scan(&questionID)
		if err != nil {
			return 0, err
		}
		for i, option := range q.Options {
			_, err = tx.Exec(ctx,
				`INSERT INTO options (question_id, option_number, body) VALUES ($1, $2, $3)`,
				questionID, i+1, option,
			)
			if err != nil {
				return 0, err
			}
		}
	}
	return examID, tx.Commit(ctx)
}

func (s *Storage) ListExams(ctx context.Context) ([]models.ExamListItem, error) {
	rows, err := s.db.Query(ctx, `SELECT id, title, teacher_id, duration_minutes FROM exams ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.ExamListItem{}
	for rows.Next() {
		var item models.ExamListItem
		if err := rows.Scan(&item.ID, &item.Title, &item.TeacherID, &item.DurationMinutes); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Storage) GetExamTitle(ctx context.Context, examID int64) (string, error) {
	var title string
	err := s.db.QueryRow(ctx, `SELECT title FROM exams WHERE id = $1`, examID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

func (s *Storage) GetOrCreateAttempt(ctx context.Context, examID, studentID int64) (int64, string, error) {
	var attemptID int64
	var status string
	err := s.db.QueryRow(ctx,
		`SELECT id, status FROM attempts WHERE exam_id = $1 AND student_id = $2`,
		examID, studentID,
	).Scan(&attemptID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.db.QueryRow(ctx,
			`INSERT INTO attempts (exam_id, student_id, status) VALUES ($1, $2, 'started') RETURNING id`,
			examID, studentID,
		).Scan(&attemptID)
		if err == nil {
			status = "started"
		}
	}
	return attemptID, status, err
}

func (s *Storage) LoadQuestions(ctx context.Context, examID int64) ([]models.QuestionView, error) {
	rows, err := s.db.Query(ctx,
		`SELECT q.id, q.body, o.option_number, o.body
		 FROM questions q JOIN options o ON o.question_id = q.id
		 WHERE q.exam_id = $1 ORDER BY q.id, o.option_number`,
		examID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := []models.QuestionView{}
	for rows.Next() {
		var id int64
		var body, optionBody string
		var number int
		if err := rows.Scan(&id, &body, &number, &optionBody); err != nil {
			return nil, err
		}
		if len(questions) == 0 || questions[len(questions)-1].ID != id {
			questions = append(questions, models.QuestionView{ID: id, Body: body})
		}
		last := len(questions) - 1
		questions[last].Options = append(questions[last].Options, models.OptionView{Number: number, Body: optionBody})
	}
	return questions, rows.Err()
}

func (s *Storage) GetAttempt(ctx context.Context, attemptID int64) (examID, studentID int64, status string, err error) {
	err = s.db.QueryRow(ctx,
		`SELECT exam_id, student_id, status FROM attempts WHERE id = $1`,
		attemptID,
	).Scan(&examID, &studentID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, "", ErrNotFound
	}
	return
}

func (s *Storage) LoadAnswerKey(ctx context.Context, examID int64) ([]int64, map[int64]int, error) {
	rows, err := s.db.Query(ctx, `SELECT id, correct_option FROM questions WHERE exam_id = $1 ORDER BY id`, examID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	ids := []int64{}
	key := map[int64]int{}
	for rows.Next() {
		var id int64
		var correct int
		if err := rows.Scan(&id, &correct); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		key[id] = correct
	}
	return ids, key, rows.Err()
}

func (s *Storage) SubmitAttempt(ctx context.Context, attemptID int64, answers []models.AnswerInput, afterSave func(context.Context) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, a := range answers {
		_, err = tx.Exec(ctx,
			`INSERT INTO attempt_answers (attempt_id, question_id, selected_option) VALUES ($1, $2, $3)`,
			attemptID, a.QuestionID, a.SelectedOption,
		)
		if err != nil {
			return err
		}
	}

	tag, err := tx.Exec(ctx,
		`UPDATE attempts SET status = 'submitted', submitted_at = now() WHERE id = $1 AND status = 'started'`,
		attemptID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrConflict
	}
	if afterSave != nil {
		if err := afterSave(ctx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Storage) MarkGraded(ctx context.Context, attemptID int64) (bool, error) {
	tag, err := s.db.Exec(ctx,
		`UPDATE attempts SET status = 'graded' WHERE id = $1 AND status = 'submitted'`,
		attemptID,
	)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 1 {
		return true, nil
	}
	var status string
	err = s.db.QueryRow(ctx, `SELECT status FROM attempts WHERE id = $1`, attemptID).Scan(&status)
	if err == nil && status == "graded" {
		return true, nil
	}
	return false, nil
}

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

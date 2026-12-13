package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/redis/go-redis/v9"
)

type examRequest struct {
	Title           string            `json:"title"`
	TeacherID       int64             `json:"teacher_id"`
	DurationMinutes int               `json:"duration_minutes"`
	Questions       []questionRequest `json:"questions"`
}

type questionRequest struct {
	Body          string   `json:"body"`
	CorrectOption int      `json:"correct_option"`
	Options       []string `json:"options"`
}

type examResponse struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	QuestionCount int    `json:"question_count"`
}

type examListItem struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	TeacherID       int64  `json:"teacher_id"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (a *app) createExam(w http.ResponseWriter, r *http.Request) {
	var req examRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if err := validateExam(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		fail(w, err, "could not save exam")
		return
	}
	defer tx.Rollback(ctx)

	title := strings.TrimSpace(req.Title)
	var examID int64
	err = tx.QueryRow(ctx,
		`INSERT INTO exams (title, teacher_id, duration_minutes)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		title, req.TeacherID, req.DurationMinutes,
	).Scan(&examID)
	if err != nil {
		fail(w, err, "could not save exam")
		return
	}

	for _, question := range req.Questions {
		var questionID int64
		err = tx.QueryRow(ctx,
			`INSERT INTO questions (exam_id, body, correct_option)
			 VALUES ($1, $2, $3)
			 RETURNING id`,
			examID, strings.TrimSpace(question.Body), question.CorrectOption,
		).Scan(&questionID)
		if err != nil {
			fail(w, err, "could not save exam")
			return
		}

		for number, option := range question.Options {
			_, err = tx.Exec(ctx,
				`INSERT INTO options (question_id, option_number, body)
				 VALUES ($1, $2, $3)`,
				questionID, number+1, strings.TrimSpace(option),
			)
			if err != nil {
				fail(w, err, "could not save exam")
				return
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		fail(w, err, "could not save exam")
		return
	}

	if err := a.cache.Del(ctx, "exams:all").Err(); err != nil {
		log.Println(err)
	}
	a.publish(ctx, "exam.created", map[string]any{
		"exam_id":    examID,
		"title":      title,
		"teacher_id": req.TeacherID,
	})

	writeJSON(w, http.StatusCreated, examResponse{
		ID:            examID,
		Title:         title,
		QuestionCount: len(req.Questions),
	})
}

func validateExam(req examRequest) error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New("title is required")
	}
	if req.TeacherID <= 0 {
		return errors.New("teacher_id must be a positive number")
	}
	if req.DurationMinutes <= 0 {
		return errors.New("duration_minutes must be greater than 0")
	}
	if len(req.Questions) == 0 {
		return errors.New("exam needs at least one question")
	}

	for _, question := range req.Questions {
		if strings.TrimSpace(question.Body) == "" {
			return errors.New("question text is required")
		}
		if question.CorrectOption < 1 || question.CorrectOption > 4 {
			return errors.New("correct_option must be 1, 2, 3, or 4")
		}
		if len(question.Options) != 4 {
			return errors.New("each question needs exactly 4 options")
		}
		for _, option := range question.Options {
			if strings.TrimSpace(option) == "" {
				return errors.New("option text is required")
			}
		}
	}
	return nil
}

func (a *app) listExams(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	cached, err := a.cache.Get(ctx, "exams:all").Bytes()
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached)
		return
	}
	if err != redis.Nil {
		log.Println(err)
	}

	rows, err := a.db.Query(ctx,
		`SELECT id, title, teacher_id, duration_minutes
		 FROM exams
		 ORDER BY id`)
	if err != nil {
		fail(w, err, "could not load exams")
		return
	}
	defer rows.Close()

	exams := []examListItem{}
	for rows.Next() {
		var exam examListItem
		if err := rows.Scan(&exam.ID, &exam.Title, &exam.TeacherID, &exam.DurationMinutes); err != nil {
			fail(w, err, "could not load exams")
			return
		}
		exams = append(exams, exam)
	}
	if err := rows.Err(); err != nil {
		fail(w, err, "could not load exams")
		return
	}

	body, err := json.Marshal(exams)
	if err != nil {
		fail(w, err, "could not load exams")
		return
	}
	if err := a.cache.Set(ctx, "exams:all", body, 0).Err(); err != nil {
		log.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

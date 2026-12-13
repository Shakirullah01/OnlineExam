package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Shakirullah01/OnlineExam/result-service/resultpb"
)

//go:embed schema.sql
var schemaFile embed.FS

type app struct {
	db     *pgxpool.Pool
	cache  *redis.Client
	events *kafka.Writer
	grader resultpb.ResultClient
}

func main() {
	log.Fatal(run(context.Background()))
}

func run(ctx context.Context) error {
	service, err := connect(ctx)
	if err != nil {
		return err
	}

	go service.listenForGrades(ctx)

	server := &http.Server{Addr: ":8081", Handler: service.routes()}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		server.Shutdown(shutdownCtx)
	}()

	log.Println("exam-service is listening on http://localhost:8081")
	err = server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func connect(ctx context.Context) (*app, error) {
	db, err := pgxpool.New(ctx, "postgres://admin:admin@localhost:15432/exam_db?sslmode=disable")
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		return nil, err
	}
	if err := createTables(ctx, db); err != nil {
		return nil, err
	}

	cache := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := cache.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	graderConn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &app{
		db:    db,
		cache: cache,
		events: &kafka.Writer{
			Addr:                   kafka.TCP("localhost:9092"),
			AllowAutoTopicCreation: true,
			Balancer:               &kafka.LeastBytes{},
			BatchTimeout:           10 * time.Millisecond,
		},
		grader: resultpb.NewResultClient(graderConn),
	}, nil
}

func createTables(ctx context.Context, db *pgxpool.Pool) error {
	raw, err := schemaFile.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	for _, part := range strings.Split(string(raw), ";") {
		stmt := strings.TrimSpace(part)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) routes() http.Handler {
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

func (a *app) health(w http.ResponseWriter, r *http.Request) {
	if err := a.db.Ping(r.Context()); err != nil {
		http.Error(w, "database is down", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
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

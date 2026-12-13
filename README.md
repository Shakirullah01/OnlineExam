# OnlineExam

Coursework. Two Go services for online exams.

## Services

- exam-service — HTTP `:8081` (create exam, start, submit)
- result-service — HTTP `:8082`, gRPC `:50051` (score + results)

Infra: `docker compose up -d` (Postgres, Redis, Kafka, Kafka UI, Swagger)

## How it works

1. Client calls exam-service over HTTP
2. On submit, exam-service calls result-service over gRPC to get the score
3. Kafka events: `exam.created`, `exam.submitted`, `result.calculated`
4. Redis caches the exam list and results

## Run

```bash
docker compose up -d
cd result-service && go run .
cd exam-service && go run .
```

Swagger: http://localhost:8083

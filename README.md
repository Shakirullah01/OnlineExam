# OnlineExam

gRPC only. Structure mirrors expenses example.

## Run

```bash
docker compose up -d
go run ./cmd/result-service
go run ./cmd/exam-service
```

- result-service `:50051`
- exam-service `:50052`
- Kafka UI: http://localhost:8080

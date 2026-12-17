# OnlineExam

gRPC + gRPC-Gateway + Swagger (same style as teacher examples).

## Run

```bash
docker compose up -d
go run ./cmd/result-service
go run ./cmd/exam-service
```

- result-service gRPC `:50051`, Swagger http://localhost:8082/docs/
- exam-service gRPC `:50052`, Swagger http://localhost:8081/docs/
- Kafka UI: http://localhost:8080

Optional: set `swaggerPath` env to swagger json (defaults to `internal/pb/swagger/...`).

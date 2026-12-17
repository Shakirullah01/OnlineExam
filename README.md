# OnlineExam

Works through Swagger. Uses Kafka and Redis.

## Run

```bash
docker compose up -d
go run ./cmd/result-service
go run ./cmd/exam-service
```

Swagger: http://localhost:8083  
Kafka UI: http://localhost:8080

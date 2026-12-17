# OnlineExam

gRPC services. HTTP is only grpc-gateway for Swagger.

## Run

```bash
docker compose up -d
go run ./cmd/result-service
go run ./cmd/exam-service
```

Swagger: http://localhost:8083  
Kafka UI: http://localhost:8080

exam-service: gRPC `:50052`, gateway `:8081`  
result-service: gRPC `:50051`, gateway `:8082`

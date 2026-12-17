package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/api/examapi"
	"github.com/Shakirullah01/OnlineExam/internal/consumer/resultcalculated"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/producer"
	"github.com/Shakirullah01/OnlineExam/internal/services/examservice"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

func RunExam(cfg *config.Config) error {
	ctx := context.Background()

	storage, err := examstorage.New(ctx, cfg.Database.DSN())
	if err != nil {
		return err
	}

	cache := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
	if err := cache.Ping(ctx).Err(); err != nil {
		return err
	}

	conn, err := grpc.NewClient(cfg.GRPC.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}

	events := producer.New(cfg.Kafka.Brokers())
	service := examservice.New(
		storage, cache, events, result_api.NewResultClient(conn),
		cfg.Kafka.ExamCreatedTopic, cfg.Kafka.ExamSubmittedTopic,
	)
	api := examapi.New(service)
	consumer := resultcalculated.New(service, cfg.Kafka.Brokers(), cfg.Kafka.ResultCalculatedTopic)

	go consumer.Consume(ctx)

	addr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Println("exam-service http://localhost" + addr)
	return http.ListenAndServe(addr, api.Routes())
}

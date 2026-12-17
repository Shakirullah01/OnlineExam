package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/api/resultapi"
	"github.com/Shakirullah01/OnlineExam/internal/consumer/examcreated"
	"github.com/Shakirullah01/OnlineExam/internal/consumer/examsubmitted"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	"github.com/Shakirullah01/OnlineExam/internal/producer"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultservice"
	"github.com/Shakirullah01/OnlineExam/internal/storage/resultstorage"
)

func RunResult(cfg *config.Config) error {
	ctx := context.Background()

	storage, err := resultstorage.New(ctx, cfg.Database.DSN())
	if err != nil {
		return err
	}

	cache := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
	if err := cache.Ping(ctx).Err(); err != nil {
		return err
	}

	events := producer.New(cfg.Kafka.Brokers())
	service := resultservice.New(storage, cache, events, cfg.Kafka.ResultCalculatedTopic)
	api := resultapi.New(service)

	go examcreated.New(service, cfg.Kafka.Brokers(), cfg.Kafka.ExamCreatedTopic).Consume(ctx)
	go examsubmitted.New(service, cfg.Kafka.Brokers(), cfg.Kafka.ExamSubmittedTopic).Consume(ctx)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPC.Port))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	result_api.RegisterResultServer(grpcServer, api)
	go grpcServer.Serve(lis)

	addr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Println("result-service http://localhost" + addr + " grpc://localhost:" + fmt.Sprint(cfg.GRPC.Port))
	return http.ListenAndServe(addr, api.Routes())
}

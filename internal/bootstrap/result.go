package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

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

	grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	result_api.RegisterResultServer(grpcServer, api)
	go grpcServer.Serve(lis)

	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions:   protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
			UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
		}),
	)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := result_api.RegisterResultHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		return err
	}

	httpAddr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Println("result-service grpc://localhost" + grpcAddr + " http://localhost" + httpAddr)
	return http.ListenAndServe(httpAddr, cors(mux))
}

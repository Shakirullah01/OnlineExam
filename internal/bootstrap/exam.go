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
	"github.com/Shakirullah01/OnlineExam/internal/api/examapi"
	"github.com/Shakirullah01/OnlineExam/internal/consumer/resultcalculated"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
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

	graderConn, err := grpc.NewClient(cfg.GRPC.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}

	events := producer.New(cfg.Kafka.Brokers())
	service := examservice.New(
		storage, cache, events, result_api.NewResultClient(graderConn),
		cfg.Kafka.ExamCreatedTopic, cfg.Kafka.ExamSubmittedTopic,
	)
	api := examapi.New(service)
	go resultcalculated.New(service, cfg.Kafka.Brokers(), cfg.Kafka.ResultCalculatedTopic).Consume(ctx)

	grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	exam_api.RegisterExamServiceServer(grpcServer, api)
	go grpcServer.Serve(lis)

	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions:   protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
			UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
		}),
	)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := exam_api.RegisterExamServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		return err
	}

	httpAddr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	log.Println("exam-service grpc://localhost" + grpcAddr + " http://localhost" + httpAddr)
	return http.ListenAndServe(httpAddr, cors(mux))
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

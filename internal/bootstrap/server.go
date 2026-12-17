package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	exam_server "github.com/Shakirullah01/OnlineExam/internal/api/exam_service_api"
	result_server "github.com/Shakirullah01/OnlineExam/internal/api/result_service_api"
	examcreatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_created_consumer"
	examsubmittedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_submitted_consumer"
	resultcalculatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/result_calculated_consumer"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func AppRunExam(api exam_server.ExamServiceAPI, consumer *resultcalculatedconsumer.ResultCalculatedConsumer, grpcPort, httpPort int) {
	go consumer.Consume(context.Background())
	go func() {
		if err := runGRPCExam(api, grpcPort); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()
	if err := runGatewayExam(grpcPort, httpPort); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCExam(api exam_server.ExamServiceAPI, port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	s := grpc.NewServer()
	exam_api.RegisterExamServiceServer(s, &api)
	slog.Info("gRPC-server listening", "port", port)
	return s.Serve(lis)
}

func runGatewayExam(grpcPort, httpPort int) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/exam_api/exam.swagger.json"
	}
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := exam_api.RegisterExamServiceHandlerFromEndpoint(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
		panic(err)
	}
	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "port", httpPort)
	return http.ListenAndServe(fmt.Sprintf(":%d", httpPort), r)
}

func AppRunResult(api result_server.ResultServiceAPI, created *examcreatedconsumer.ExamCreatedConsumer, submitted *examsubmittedconsumer.ExamSubmittedConsumer, grpcPort, httpPort int) {
	go created.Consume(context.Background())
	go submitted.Consume(context.Background())
	go func() {
		if err := runGRPCResult(api, grpcPort); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()
	if err := runGatewayResult(grpcPort, httpPort); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCResult(api result_server.ResultServiceAPI, port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	s := grpc.NewServer()
	result_api.RegisterResultServer(s, &api)
	slog.Info("gRPC-server listening", "port", port)
	return s.Serve(lis)
}

func runGatewayResult(grpcPort, httpPort int) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/result_api/result.swagger.json"
	}
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := result_api.RegisterResultHandlerFromEndpoint(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
		panic(err)
	}
	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "port", httpPort)
	return http.ListenAndServe(fmt.Sprintf(":%d", httpPort), r)
}

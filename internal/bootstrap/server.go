package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"

	exam_server "github.com/Shakirullah01/OnlineExam/internal/api/exam_service_api"
	result_server "github.com/Shakirullah01/OnlineExam/internal/api/result_service_api"
	examcreatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_created_consumer"
	examsubmittedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_submitted_consumer"
	resultcalculatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/result_calculated_consumer"
	"github.com/Shakirullah01/OnlineExam/internal/pb/exam_api"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func AppRunExam(api exam_server.ExamServiceAPI, consumer *resultcalculatedconsumer.ResultCalculatedConsumer, port int) {
	go consumer.Consume(context.Background())
	if err := runGRPCExam(api, port); err != nil {
		panic(fmt.Errorf("failed to run gRPC server: %v", err))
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

func AppRunResult(api result_server.ResultServiceAPI, created *examcreatedconsumer.ExamCreatedConsumer, submitted *examsubmittedconsumer.ExamSubmittedConsumer, port int) {
	go created.Consume(context.Background())
	go submitted.Consume(context.Background())
	if err := runGRPCResult(api, port); err != nil {
		panic(fmt.Errorf("failed to run gRPC server: %v", err))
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

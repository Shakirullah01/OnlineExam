package main

import (
	"fmt"
	"os"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/bootstrap"
)

func main() {
	path := os.Getenv("configPath")
	if path == "" {
		path = "config/exam.yaml"
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		panic(fmt.Sprintf("config error: %v", err))
	}

	storage := bootstrap.InitExamStorage(cfg)
	cache := bootstrap.InitCache(cfg)
	events := bootstrap.InitEventProducer(cfg)
	grader := bootstrap.InitResultClient(cfg)
	examService := bootstrap.InitExamService(storage, cache, events, grader, cfg)
	consumer := bootstrap.InitResultCalculatedConsumer(cfg, examService)
	examAPI := bootstrap.InitExamServiceAPI(examService)

	bootstrap.AppRunExam(*examAPI, consumer, cfg.GRPC.Port, cfg.HTTP.Port)
}

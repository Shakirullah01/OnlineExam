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
		path = "config/result.yaml"
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		panic(fmt.Sprintf("config error: %v", err))
	}

	storage := bootstrap.InitResultStorage(cfg)
	cache := bootstrap.InitCache(cfg)
	events := bootstrap.InitEventProducer(cfg)
	resultService := bootstrap.InitResultService(storage, cache, events, cfg)
	created := bootstrap.InitExamCreatedConsumer(cfg, resultService)
	submitted := bootstrap.InitExamSubmittedConsumer(cfg, resultService)
	resultAPI := bootstrap.InitResultServiceAPI(resultService)

	bootstrap.AppRunResult(*resultAPI, created, submitted, cfg.GRPC.Port, cfg.HTTP.Port)
}

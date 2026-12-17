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
	if err := bootstrap.RunResult(cfg); err != nil {
		panic(err)
	}
}

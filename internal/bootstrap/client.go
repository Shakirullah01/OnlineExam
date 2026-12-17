package bootstrap

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
)

func InitResultClient(cfg *config.Config) result_api.ResultClient {
	conn, err := grpc.NewClient(cfg.GRPC.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Panicf("grpc client error: %v", err)
	}
	return result_api.NewResultClient(conn)
}

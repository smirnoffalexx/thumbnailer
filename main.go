package main

import (
	"context"
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"thumbnailer/config"
	"thumbnailer/internal/app"
	"thumbnailer/internal/handlers/grpc_server"
)

func main() {
	ctx := context.Background()

	cfg := config.MustLoad()

	level, err := zerolog.ParseLevel(cfg.LoggerLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

	server, err := grpc_server.NewServer(log.Logger)

	err = app.New(ctx, log.Logger).
		WithGRPC(server.Server, fmt.Sprintf(":%d", cfg.GrpcPort)).
		Run()
	if err != nil {
		log.Fatal().Msgf("error run server: %v", err)
	}
}

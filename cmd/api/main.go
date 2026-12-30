package main

import (
	"os"

	"github.com/enriquegarcia96/devboard/internal/handler"
	"github.com/enriquegarcia96/devboard/internal/logger"
	"github.com/enriquegarcia96/devboard/internal/middlewares"
	"github.com/enriquegarcia96/devboard/internal/server"
)

func main() {

	// logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	// 	Level: slog.LevelInfo,
	// }))

	logger := logger.New(logger.DefaultConfig())

	//aqui aranda el servidor
	srv := server.New(":8080", logger)

	srv.Use(middlewares.Recovery(logger))
	srv.Use(middlewares.Logger(logger))

	healthHander := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /health", healthHander)
	srv.RegisterRoutes("GET /ready", healthHander)

	if err := srv.Start(); err != nil {
		logger.Error("error fatal", "error", err)
		os.Exit(1)
		// log.Fatalf("error al iniciar el servidor %v", err)
	}
}

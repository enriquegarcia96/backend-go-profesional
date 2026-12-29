package main

import (
	"log"

	"github.com/enriquegarcia96/devboard/internal/handler"
	"github.com/enriquegarcia96/devboard/internal/server"
)

func main() {
	//aqui aranda el servidor
	srv := server.New(":8080")

	healthHander := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /health", healthHander)
	srv.RegisterRoutes("GET /ready", healthHander)

	log.Println("Servidor inciando en :8080")

	if err := srv.Start(); err != nil {
		log.Fatalf("error al iniciar el servidor %v", err)
	}
}

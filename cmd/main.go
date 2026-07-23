package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "Server: ", log.LstdFlags)
	tryServer := server.CreateServer(logger)
	logger.Println("Server work on port :8080")
	err := tryServer.Server.ListenAndServe()
	if err != nil {
		logger.Fatalf("Critical error load server: %v", err)
	}
}

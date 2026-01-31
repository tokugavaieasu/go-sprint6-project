package main

import (
	"log"
	"os"
	"net/http"
	"go-sprint6-project/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "HTTP-SERVER: ", log.Ldate|log.Ltime|log.Lshortfile)
	srv := server.New(logger)
	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
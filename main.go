package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/bSushil/comparemarket/src/config"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dbConn, cfg := config.InitDB(logger)
	app := config.Application{
		Config: cfg,
		Db:     dbConn,
	}

	if err := app.Mount(); err != nil {
		log.Fatalf("Error starting server: %v", err)
		slog.Error("Error starting server", "error", err)
		os.Exit(1)
	}
	slog.Info("Server started successfully", "address", cfg.Addr)
}

func main() {

}

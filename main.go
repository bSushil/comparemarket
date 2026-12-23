package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/bSushil/comparemarket/src/config"
	"github.com/bSushil/comparemarket/src/routes"
	"github.com/bSushil/comparemarket/src/utils"
	"github.com/bSushil/comparemarket/src/validation"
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

	config.SetDB(dbConn) //set the global database connection instance

	r := app.Mount()
	routes.InitRoutes(r)
	validation.RegisterValidators()

	port := utils.GetEnv("PORT", "8080")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		slog.Error("Error starting server", "error", err)
		os.Exit(1)
	}
	slog.Info("Server started successfully", "address", cfg.Addr)
}

func main() {

}

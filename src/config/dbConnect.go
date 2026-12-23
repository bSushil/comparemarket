package config

import (
	"log"
	"log/slog"
	"os"
	"strconv"

	"github.com/bSushil/comparemarket/src/utils"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DBInstance struct {
	DB *gorm.DB
}

var DB *DBInstance

func InitDB(logger *slog.Logger) (*gorm.DB, AppConfig) {
	// Connect to the database
	dbPort, err := strconv.Atoi(utils.GetEnv("DB_PORT", "3306"))
	if err != nil {
		log.Fatalf("Invalid DB_PORT value: %v", err)
	}

	dbUser := utils.GetEnv("DB_USER", "root")
	dbPassword := utils.GetEnv("DB_PASSWORD", "gandaki007")
	dbName := utils.GetEnv("DB_NAME", "coalition")
	dbHost := utils.GetEnv("DB_HOST", "localhost")

	// Set the environment variables for the database connection
	os.Setenv("GOOSE_DRIVER", "mysql")
	os.Setenv("GOOSE_DBSTRING", dbUser+":"+dbPassword+"@tcp("+dbHost+":"+strconv.Itoa(dbPort)+")/"+dbName)
	os.Setenv("GOOSE_MIGRATION_DIR", "/mnt/200GB/projects/comparemarket/database/migrations")

	cfg := AppConfig{
		Addr: "localhost:8080",
		dbConfig: dbConfig{
			dsn: utils.GetEnv("GOOSE_DBSTRING", "root:gandaki007@tcp(localhost:6606)/coalition"),
		},
	}

	dbConn, err := gorm.Open(mysql.Open(cfg.dbConfig.dsn), nil)
	if err != nil {
		logger.Error("Error connecting to database", "error", err)
	}
	logger.Info("Connected to database", "dsn", cfg.dbConfig.dsn)
	return dbConn, cfg
}

func GetDB() *gorm.DB {
	if DB == nil {
		slog.Error("Database connection is not initialized")
	}
	return DB.DB
}

// SetDB sets the global database connection instance
func SetDB(db *gorm.DB) {
	DB = &DBInstance{DB: db}
}

// CloseDB closes the database connection
func CloseDB() {
	if DB != nil && DB.DB != nil {
		sqlDB, err := DB.DB.DB()
		if err != nil {
			slog.Error("Error getting sql.DB from gorm.DB", "error", err)
			return
		}
		err = sqlDB.Close()
		if err != nil {
			slog.Error("Error closing database connection", "error", err)
		}
	}
}

// MigrateDB performs database migrations using Goose
func MigrateDB() error {
	gooseDriver := os.Getenv("GOOSE_DRIVER")
	gooseDBString := os.Getenv("GOOSE_DBSTRING")
	gooseMigrationDir := os.Getenv("GOOSE_MIGRATION_DIR")

	if gooseDriver == "" || gooseDBString == "" || gooseMigrationDir == "" {
		return nil // Skip migration if any of the required environment variables are missing
	}

	err := utils.RunGooseMigrations(gooseDriver, gooseDBString, gooseMigrationDir)
	if err != nil {
		slog.Error("Error running Goose migrations", "error", err)
		return err
	}
	slog.Info("Database migrations completed successfully")
	return nil
}

// Paginate provides a reusable GORM scope for offset-based pagination
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// Fallback defaults for safety
		if page <= 0 {
			page = 1
		}
		switch {
		case pageSize > 100:
			pageSize = 100 // Limit maximum page size to prevent abuse
		case pageSize <= 0:
			pageSize = 10
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

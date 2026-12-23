package config

import (
	"time"

	"github.com/bSushil/comparemarket/src/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Application struct {
	// Add any dependencies or configurations needed for the application
	Config AppConfig
	Db     *gorm.DB
}

type AppConfig struct {
	// Add any configuration fields needed for the application
	Addr     string
	dbConfig dbConfig
}

type dbConfig struct {
	// Add any database configuration fields needed for the application
	dsn string
}

func (app *Application) Mount() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ResponseFormatterMiddleware())
	r.Use(middleware.Logger())
	rateLimiter := middleware.NewRateLimiter(50, time.Minute)
	r.Use(rateLimiter.RateLimiterMiddleware())

	return r
}

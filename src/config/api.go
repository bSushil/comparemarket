package config

import (
	"net/http"
	"time"

	"github.com/bSushil/comparemarket/src/middleware"
	"github.com/bSushil/comparemarket/src/utils"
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

	initRoutes(r)

	port := utils.GetEnv("PORT", "8080")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
	return r
}

func initRoutes(r *gin.Engine) {
	// Define your routes here
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
	})

	// Example route for products
	// r.GET("/products", func(c *gin.Context) {
	// 	// Handle product listing logic here
	// 	c.JSON(http.StatusOK, gin.H{"message": "List of products"})
	// })
}

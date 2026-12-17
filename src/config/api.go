package config

import (
	"net/http"
	"time"

	"github.com/bSushil/comparemarket/src/middleware"
	user_controllers "github.com/bSushil/comparemarket/src/modules/users/controllers"
	user_repositories "github.com/bSushil/comparemarket/src/modules/users/repositories"
	user_services "github.com/bSushil/comparemarket/src/modules/users/services"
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

	userRepository := user_repositories.NewUserRepository()
	userService := user_services.NewUserService(userRepository)
	userController := user_controllers.NewHandler(userService)

	// api versioning
	api := r.Group("/api/v1")
	{
		// api.POST("/users", userController.CreateUser)
		// api.GET("/users/:id", userController.GetUserByID)
		// api.GET("/users/email/:email", userController.GetUserByEmail)
		// api.PUT("/users/:id", userController.UpdateUser)
		// api.DELETE("/users/:id", userController.DeleteUser)
		api.POST("/login", userController.LoginUser)
	}

	// Example route for products
	// r.GET("/products", func(c *gin.Context) {
	// 	// Handle product listing logic here
	// 	c.JSON(http.StatusOK, gin.H{"message": "List of products"})
	// })
}

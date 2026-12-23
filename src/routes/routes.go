package routes

import (
	"net/http"

	user_controllers "github.com/bSushil/comparemarket/src/modules/users/controllers"
	user_repositories "github.com/bSushil/comparemarket/src/modules/users/repositories"
	user_services "github.com/bSushil/comparemarket/src/modules/users/services"
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	// Define your routes here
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
		api.POST("/users", userController.CreateUser)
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

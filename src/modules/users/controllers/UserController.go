package user_controllers

import (
	user_services "github.com/bSushil/comparemarket/src/modules/users/services"
	"github.com/bSushil/comparemarket/src/utils"
	"github.com/bSushil/comparemarket/src/validation"
	"github.com/gin-gonic/gin"
)

type handler struct {
	service *user_services.UserService
}

type UserCreateRequest struct {
	Name     string `json:"name" binding:"required,alphaspace"`
	Password string `json:"password" binding:"required,strong_password,min=8,max=72"`
	Email    string `json:"email" binding:"required,email,unique_user_email"`
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func NewHandler(service *user_services.UserService) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) CreateUser(c *gin.Context) {
	// Implement the logic to handle user creation
	var requestBody UserCreateRequest

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		validation.ShowValidationErrors(err, c)
		return
	}

	user := &utils.UserRequestDetail{
		Name:     requestBody.Name,
		Email:    requestBody.Email,
		Password: requestBody.Password,
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	userDetail, err := h.service.CreateUser(user)
	if err != nil {
		c.AbortWithStatusJSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{"message": "User created successfully", "data": userDetail})
}

func (h *handler) GetUserByID(c *gin.Context) {
	// Implement the logic to handle retrieving a user by ID
}

func (h *handler) GetUserByEmail(c *gin.Context) {
	// Implement the logic to handle retrieving a user by email
}

func (h *handler) UpdateUser(c *gin.Context) {
	// Implement the logic to handle updating a user
}

func (h *handler) DeleteUser(c *gin.Context) {
	// Implement the logic to handle deleting a user
}

func (h *handler) LoginUser(c *gin.Context) {
	// Implement the logic to handle user login
	var requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	user, err := h.service.LoginUser(requestBody.Email, requestBody.Password)
	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	token := utils.CreateUserToken(user.ID)
	c.JSON(200, gin.H{"token": token})
}

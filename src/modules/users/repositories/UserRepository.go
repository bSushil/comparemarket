package user_repositories

import (
	"github.com/bSushil/comparemarket/src/config"
	user_models "github.com/bSushil/comparemarket/src/modules/users/models"
	"github.com/bSushil/comparemarket/src/utils"
)

type UserRepository struct {
	userModel user_models.User
}

func NewUserRepository() *UserRepository {
	userModel := user_models.User{}
	return &UserRepository{
		userModel: userModel,
	}
}

func (r *UserRepository) CreateUser(user *utils.UserRequestDetail) (*user_models.User, error) {
	// Implement the logic to create a user in the database
	r.userModel.Name = user.Name
	r.userModel.Email = user.Email
	r.userModel.Password = user.Password
	r.userModel.Status = user.Status

	dbConn := config.GetDB()
	result := dbConn.Create(&r.userModel)
	if result.Error != nil {
		return nil, result.Error
	}

	return &r.userModel, nil
}

func (r *UserRepository) GetUserByID(id uint) (*user_models.User, error) {
	dbConn := config.GetDB()
	var user user_models.User
	result := dbConn.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*user_models.User, error) {
	dbConn := config.GetDB()
	var user user_models.User
	result := dbConn.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) UpdateUser(user *user_models.User) error {
	// Implement the logic to update a user in the database
	return nil
}

func (r *UserRepository) DeleteUser(id uint) error {
	// Implement the logic to delete a user from the database
	return nil
}

func (r *UserRepository) LoginUser(email, password string) (*user_models.User, error) {
	// Implement the logic to authenticate a user and return their details
	return nil, nil
}

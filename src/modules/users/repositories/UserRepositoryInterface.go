package user_repositories

import (
	user_models "github.com/bSushil/comparemarket/src/modules/users/models"
	"github.com/bSushil/comparemarket/src/utils"
)

type UserRepositoryInterface interface {
	CreateUser(user *utils.UserRequestDetail) (*user_models.User, error)
	GetUserByID(id uint) (*user_models.User, error)
	GetUserByEmail(email string) (*user_models.User, error)
	UpdateUser(user *user_models.User) error
	DeleteUser(id uint) error
	LoginUser(email, password string) (*user_models.User, error)
}

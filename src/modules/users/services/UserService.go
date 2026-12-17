package user_services

import (
	user_models "github.com/bSushil/comparemarket/src/modules/users/models"
	user_repositories "github.com/bSushil/comparemarket/src/modules/users/repositories"
	"github.com/bSushil/comparemarket/src/utils"
)

type UserService struct {
	userRepository user_repositories.UserRepositoryInterface
}

func NewUserService(userRepository user_repositories.UserRepositoryInterface) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) CreateUser(user *utils.UserRequestDetail) (*user_models.User, error) {
	return s.userRepository.CreateUser(user)
}

func (s *UserService) GetUserByID(id uint) (*user_models.User, error) {
	return s.userRepository.GetUserByID(id)
}

func (s *UserService) GetUserByEmail(email string) (*user_models.User, error) {
	return s.userRepository.GetUserByEmail(email)
}

func (s *UserService) UpdateUser(user *user_models.User) error {
	return s.userRepository.UpdateUser(user)
}

func (s *UserService) DeleteUser(id uint) error {
	return s.userRepository.DeleteUser(id)
}

func (s *UserService) LoginUser(email, password string) (*user_models.User, error) {
	return s.userRepository.LoginUser(email, password)
}

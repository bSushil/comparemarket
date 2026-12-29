package validation

import (
	"errors"
	"unicode"

	user_repositories "github.com/bSushil/comparemarket/src/modules/users/repositories"
	user_services "github.com/bSushil/comparemarket/src/modules/users/services"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var UniqueUserEmail validator.Func = func(fl validator.FieldLevel) bool {
	emailField := fl.Field().String()

	userRepository := user_repositories.NewUserRepository()
	userService := user_services.NewUserService(userRepository)
	_, err := userService.GetUserByEmail(emailField)
	if err != nil {
		return false // Email already exists
	}

	return true
}

var StrongPassword validator.Func = func(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	return ValidatePassword(password) == nil
}

func ValidatePassword(password string) error {
	// Bcrypt has a strict 72-byte limit; check byte length before hashing
	if len(password) > 72 {
		return errors.New("password must not exceed 72 bytes")
	}

	var (
		hasMinLen  = false
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
		charCount  = 0
	)

	for _, char := range password {
		charCount++
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		case unicode.IsSpace(char):
			return errors.New("password cannot contain whitespace")
		}
	}

	if charCount >= 12 {
		hasMinLen = true
	}

	if !hasMinLen {
		return errors.New("password must be at least 12 characters long")
	}
	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return errors.New("password must contain at least one number")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	return nil
}

func RegisterValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// "notblank" is the tag name you will use in your struct tags
		v.RegisterValidation("unique_user_email", UniqueUserEmail)
		v.RegisterValidation("strong_password", StrongPassword)
	}
}

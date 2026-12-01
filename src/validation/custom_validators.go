package validation

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var UniqueUserEmail validator.Func = func(fl validator.FieldLevel) bool {
	// emailField := fl.Field().String()

	// var userModel models.User

	// if result := config.DB.DB.First(&userModel, "email=?", emailField); result.Error == nil {
	// 	return false
	// }
	return true
}

func RegisterValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// "notblank" is the tag name you will use in your struct tags
		v.RegisterValidation("unique_user_email", UniqueUserEmail)
	}
}

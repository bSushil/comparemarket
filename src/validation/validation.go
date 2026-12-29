package validation

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func formatValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "The " + fe.Field() + " field is required."
	case "email":
		return "The " + fe.Field() + " must be a valid email address."
	case "min":
		return "The " + fe.Field() + " must be at least " + fe.Param() + " characters."
	case "max":
		return "The " + fe.Field() + " must be at most " + fe.Param() + " characters."
	case "unique_user_email":
		return "The " + fe.Field() + " must be unique "
	case "strong_password":
		return showPassowrdValidationError(fe)
	default:
		return "The " + fe.Field() + " is invalid on rule '" + fe.Tag() + "'."
	}
}

func showPassowrdValidationError(fe validator.FieldError) string {
	fieldValue := fe.Value().(string)
	err := ValidatePassword(fieldValue)
	if err != nil {
		return "The " + fe.Field() + " is invalid: " + err.Error()
	}

	return "The " + fe.Field() + " is invalid."
}

func ShowValidationErrors(err error, c *gin.Context) {
	var ve validator.ValidationErrors
	if ok := errors.As(err, &ve); ok {
		errors := make(map[string][]string)

		for _, fe := range ve {
			field := strings.ToLower(fe.Field())
			message := formatValidationError(fe)
			errors[field] = append(errors[field], message)
		}

		c.AbortWithStatusJSON(http.StatusBadRequest, errors)
	}

}

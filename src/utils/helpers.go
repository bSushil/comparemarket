package utils

import (
	"os"

	"golang.org/x/crypto/bcrypt"
)

func GetEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func SetEnv(key, value string) error {
	err := os.Setenv(key, value)
	if err != nil {
		return err
	}
	return nil
}

func UnsetEnv(key string) error {
	err := os.Unsetenv(key)
	if err != nil {
		return err
	}
	return nil
}

func CreateUserToken(userID uint) string {
	// Implement the logic to create a user token based on the user ID
	return ""
}

func HashPassword(password string) (string, error) {
	// Implement the logic to hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func RunGooseMigrations(gooseDriver, gooseDBString, gooseMigrationDir string) error {

	if gooseDriver == "" || gooseDBString == "" || gooseMigrationDir == "" {
		return nil // Skip migration if any of the required environment variables are missing
	}

	// err := goose.Run("up", gooseDBString, gooseMigrationDir)
	// if err != nil {
	// 	return err
	// }
	return nil
}

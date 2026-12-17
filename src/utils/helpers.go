package utils

import (
	"os"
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

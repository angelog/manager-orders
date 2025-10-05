package services

import (
	"go-api/cmd/database"
	"go-api/cmd/models"
)

func CreateUser(user *models.User, password string) error {
	if err := user.SetPassword(password); err != nil {
		return err
	}
	return database.DB.Create(user).Error
}

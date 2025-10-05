package database

import "go-api/cmd/models"

func MigrateAll() {
	DB.AutoMigrate(
		&models.User{},
		&models.Customer{},
		&models.Address{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	)
}

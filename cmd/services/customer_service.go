package services

import (
	"go-api/cmd/database"
	"go-api/cmd/models"
)

func CreateCustomer(customer *models.Customer) error {
	return database.DB.Create(customer).Error
}

func GetCustomers() ([]models.Customer, error) {
	var customers []models.Customer
	err := database.DB.Preload("Addresses").Find(&customers).Error
	return customers, err
}

func GetCustomerByID(id uint) (*models.Customer, error) {
	var customer models.Customer
	err := database.DB.Preload("Addresses").First(&customer, id).Error
	return &customer, err
}

func UpdateCustomer(customer *models.Customer) error {
	return database.DB.Save(customer).Error
}

func DeleteCustomer(id uint) error {
	return database.DB.Delete(&models.Customer{}, id).Error
}

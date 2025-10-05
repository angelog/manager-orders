package models

import "gorm.io/gorm"

type Address struct {
	gorm.Model
	CustomerID uint   `json:"customer_id"`
	Street     string `json:"street"`
	Number     string `json:"number"`
	City       string `json:"city"`
	State      string `json:"state"`
	ZipCode    string `json:"zip_code"`
}

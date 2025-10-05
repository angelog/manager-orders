package models

import "gorm.io/gorm"

type Customer struct {
	gorm.Model
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Addresses []Address `json:"addresses"`
	Orders    []Order   `json:"orders"`
}

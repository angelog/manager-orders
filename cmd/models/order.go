package models

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	UserID     uint        `json:"user_id"`     // Quem criou o pedido
	CustomerID uint        `json:"customer_id"` // Para qual cliente é o pedido
	AddressID  uint        `json:"address_id"`  // Endereço de entrega do cliente
	Status     string      `json:"status"`      // pending, paid, shipped, delivered, canceled
	Total      float64     `json:"total"`
	Items      []OrderItem `json:"items"`
}

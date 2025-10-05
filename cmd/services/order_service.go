package services

import (
	"errors"
	"go-api/cmd/database"
	"go-api/cmd/models"
)

type CreateOrderInput struct {
	UserID     uint             `json:"user_id"`
	CustomerID uint             `json:"customer_id"`
	AddressID  uint             `json:"address_id"`
	Items      []OrderItemInput `json:"items"`
}

type OrderItemInput struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

func CreateOrder(input CreateOrderInput) (*models.Order, error) {
	if len(input.Items) == 0 {
		return nil, errors.New("pedido precisa ter pelo menos 1 item")
	}

	var order models.Order
	order.UserID = input.UserID
	order.CustomerID = input.CustomerID
	order.AddressID = input.AddressID
	order.Status = "pending"

	// Carregar produtos e calcular total
	var total float64
	for _, item := range input.Items {
		var product models.Product
		if err := database.DB.First(&product, item.ProductID).Error; err != nil {
			return nil, errors.New("produto não encontrado")
		}
		if product.Stock < item.Quantity {
			return nil, errors.New("estoque insuficiente para " + product.Name)
		}

		// Subtrair estoque
		product.Stock -= item.Quantity
		database.DB.Save(&product)

		order.Items = append(order.Items, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})

		total += float64(item.Quantity) * product.Price
	}

	order.Total = total

	if err := database.DB.Create(&order).Error; err != nil {
		return nil, err
	}

	return &order, nil
}

func GetOrders() ([]models.Order, error) {
	var orders []models.Order
	// Preload para trazer Customer, User, Address e OrderItems com Product
	err := database.DB.
		Preload("Customer").
		Preload("Customer.Addresses").
		Preload("User").
		Preload("Address").
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Find(&orders).Error

	return orders, err
}

func GetOrdersByCustomer(customerID uint) ([]models.Order, error) {
	var orders []models.Order
	err := database.DB.
		Where("customer_id = ?", customerID).
		Preload("Customer").
		Preload("Customer.Addresses").
		Preload("User").
		Preload("Address").
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Find(&orders).Error

	return orders, err
}

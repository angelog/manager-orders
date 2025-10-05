package main

import (
	"go-api/cmd/controllers"
	"go-api/cmd/database"
	"go-api/cmd/middleware"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("Nenhum arquivo .env encontrado")
	}

	database.Connect()
	database.MigrateAll()

	r := gin.Default()
	r.POST("/login", controllers.Login)

	// rotas protegidas
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/users", controllers.GetUsers)
		auth.POST("/users", controllers.CreateUser)

		auth.POST("/customers", controllers.CreateCustomer)
		auth.GET("/customers", controllers.GetCustomers)
		auth.GET("/customers/:id", controllers.GetCustomerByID)
		auth.PUT("/customers/:id", controllers.UpdateCustomer)
		auth.DELETE("/customers/:id", controllers.DeleteCustomer)

		auth.POST("/products", controllers.CreateProduct)
		auth.GET("/products", controllers.GetProducts)
		auth.GET("/products/:id", controllers.GetProductByID)
		auth.PUT("/products/:id", controllers.UpdateProduct)
		auth.DELETE("/products/:id", controllers.DeleteProduct)

		auth.POST("/orders", controllers.CreateOrder)
		auth.GET("/orders", controllers.GetOrders)
		auth.GET("/customers/:id/orders", controllers.GetOrdersByCustomer)
	}

	r.Run(":8080")
}

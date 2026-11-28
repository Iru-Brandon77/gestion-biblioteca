package main

import (
	"log"
	"net/http"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/routes"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"OPTIONS",
			"DELETE",
		},
		AllowHeaders: []string{
			"Content-Type",
			"Origin",
			"Accept",
		},
	}))

	//Ruta inicial del sistema
	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Sistema de gestion de biblioteca esta funcionando",
			"status":  "ok",
		})
	})

	//Conexión del módulo de libros
	bookRepository := books.NewBookRepository("data/books.json")
	bookService := books.NewBookService(bookRepository)
	bookHandler := books.NewBookHandler(bookService)
	routes.RegisterBookRoutes(router, bookHandler)

	//Conexión del módulo de clientes
	clientRepository := clients.NewClientRepository("data/clients.json")
	clientService := clients.NewClientService(clientRepository)
	clientHandler := clients.NewClientHandler(clientService)
	routes.RegisterClientRoutes(router, clientHandler)

	//Conexión del módulo de alquileres
	rentalRepository := rentals.NewRentalRepository("data/rentals.json")
	rentalService := rentals.NewRentalService(rentalRepository, bookService, clientService)
	rentalHandler := rentals.NewRentalHandler(rentalService)
	routes.RegisterRentalRoutes(router, rentalHandler)

	//Servidor iniciado
	log.Printf("Servidor iniciado en http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Error al iniciar servidor", err)
	}
}

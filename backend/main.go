package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/openlibrary"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/routes"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/search"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// main configura CORS, conecta cada módulo (repositorio, servicio y handler)
// y levanta el servidor en el puerto 8080.
func main() {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"https://gestion-biblioteca-eight.vercel.app",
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

	//Conexión del módulo de búsqueda
	searchHandler := search.NewSearchHandler(bookService, clientService, rentalService)
	routes.RegisterSearchRoutes(router, searchHandler)

	//Conexión del módulo de Open Library
	openLibraryClient := openlibrary.NewClient(openlibrary.DefaultBaseURL, 8*time.Second)
	openLibraryHandler := openlibrary.NewOpenLibraryHandler(openLibraryClient)
	routes.RegisterOpenLibraryRoutes(router, openLibraryHandler)

	//Servidor iniciado
	log.Printf("Servidor iniciado en http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Error al iniciar servidor", err)
	}
}

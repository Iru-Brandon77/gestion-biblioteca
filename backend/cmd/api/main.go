package main

import (
	"log"
	"net/http"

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

	//Servidor iniciado
	log.Printf("Servidor iniciado en http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Error al iniciar servidor", err)
	}
}

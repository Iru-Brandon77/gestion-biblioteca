package routes

import (
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
	"github.com/gin-gonic/gin"
)

// Registrar las rutas del módulo de libros
func RegisterBookRoutes(router *gin.Engine, handler *books.BookHandler) {
	group := router.Group("/api/books")
	group.GET("", handler.GetAll)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Create)
	group.PUT("/:id", handler.Update)
	group.DELETE("/:id", handler.Delete)
}

// Registrar las rutas del módulo de clientes
func RegisterClientRoutes(router *gin.Engine, handler *clients.ClientHandler) {
	group := router.Group("/api/clients")
	group.GET("", handler.GetAll)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Create)
	group.PUT("/:id", handler.Update)
}

// Registrar las rutas del módulo de alquileres
func RegisterRentalRoutes(router *gin.Engine, handler *rentals.RentalHandler) {
	group := router.Group("/api/rentals")
	group.GET("", handler.GetHistory)
	group.GET("/active", handler.GetActive)
	group.GET("/overdue", handler.GetOverdue)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Rent)
	group.POST("/:id/return", handler.Return)
}

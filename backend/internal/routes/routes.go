package routes

import (
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/openlibrary"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/search"
	"github.com/gin-gonic/gin"
)

// RegisterBookRoutes registra el CRUD de libros en /api/books.
func RegisterBookRoutes(router *gin.Engine, handler *books.BookHandler) {
	group := router.Group("/api/books")
	group.GET("", handler.GetAll)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Create)
	group.PUT("/:id", handler.Update)
	group.DELETE("/:id", handler.Delete)
}

// RegisterClientRoutes registra las rutas de clientes en /api/clients.
func RegisterClientRoutes(router *gin.Engine, handler *clients.ClientHandler) {
	group := router.Group("/api/clients")
	group.GET("", handler.GetAll)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Create)
	group.PUT("/:id", handler.Update)
}

// RegisterRentalRoutes registra las rutas de alquileres en /api/rentals.
func RegisterRentalRoutes(router *gin.Engine, handler *rentals.RentalHandler) {
	group := router.Group("/api/rentals")
	group.GET("", handler.GetHistory)
	group.GET("/active", handler.GetActive)
	group.GET("/overdue", handler.GetOverdue)
	group.GET("/:id", handler.GetByID)
	group.POST("", handler.Rent)
	group.POST("/:id/return", handler.Return)
}

// RegisterSearchRoutes registra las búsquedas y el resumen del inventario.
func RegisterSearchRoutes(router *gin.Engine, handler *search.SearchHandler) {
	router.GET("/api/books/search", handler.SearchBooks)
	router.GET("/api/clients/search", handler.SearchClients)
	router.GET("/api/books/summary", handler.Summary)
}

// RegisterOpenLibraryRoutes registra la consulta de autocompletado.
func RegisterOpenLibraryRoutes(router *gin.Engine, handler *openlibrary.OpenLibraryHandler) {
	router.GET("/api/openlibrary/lookup", handler.Lookup)
}

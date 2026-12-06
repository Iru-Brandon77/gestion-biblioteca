package rentals

import (
	"errors"
	"net/http"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/gin-gonic/gin"
)

// RentalManager es la interfaz con las operaciones que el handler necesita.
type RentalManager interface {
	GetHistory(bookID string, clientID string) ([]RentalDetail, error)
	GetActive() ([]RentalDetail, error)
	GetOverdue() ([]RentalDetail, error)
	GetByID(id string) (Rental, error)
	Rent(input RentalInput) (Rental, error)
	Return(id string) (Rental, error)
}

// RentalHandler recibe las peticiones HTTP de alquileres y responde en JSON.
type RentalHandler struct {
	service RentalManager
}

// NewRentalHandler crea el handler con el servicio de alquileres.
func NewRentalHandler(service RentalManager) *RentalHandler {
	return &RentalHandler{
		service: service,
	}
}

// errorStatus traduce los errores de alquileres, libros y clientes a códigos HTTP:
// 404 no encontrado, 409 conflicto de stock o estado, 400 datos inválidos.
func errorStatus(err error) int {
	switch {
	case errors.Is(err, ErrRentalNotFound), errors.Is(err, books.ErrBookNotFound),
		errors.Is(err, clients.ErrClientNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrAlreadyReturned), errors.Is(err, books.ErrNoCopies),
		errors.Is(err, books.ErrNoRentedCopies):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidRental):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// respondError envía el error como {"error": "mensaje"} con su código HTTP.
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// GetHistory responde GET /api/rentals; acepta ?bookId= y ?clientId= opcionales.
func (h *RentalHandler) GetHistory(c *gin.Context) {
	rentals, err := h.service.GetHistory(c.Query("bookId"), c.Query("clientId"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// GetActive responde GET /api/rentals/active.
func (h *RentalHandler) GetActive(c *gin.Context) {
	rentals, err := h.service.GetActive()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// GetOverdue responde GET /api/rentals/overdue.
func (h *RentalHandler) GetOverdue(c *gin.Context) {
	rentals, err := h.service.GetOverdue()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// GetByID responde GET /api/rentals/:id con un solo alquiler.
func (h *RentalHandler) GetByID(c *gin.Context) {
	rental, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rental)
}

// Rent responde POST /api/rentals y devuelve 201 con el alquiler creado.
func (h *RentalHandler) Rent(c *gin.Context) {
	var input RentalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos del alquiler no válidos"})
		return
	}
	rental, err := h.service.Rent(input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, rental)
}

// Return responde POST /api/rentals/:id/return con el alquiler ya devuelto.
func (h *RentalHandler) Return(c *gin.Context) {
	rental, err := h.service.Return(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rental)
}

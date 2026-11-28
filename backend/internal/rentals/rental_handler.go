package rentals

import (
	"errors"
	"net/http"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/gin-gonic/gin"
)

// Esta estructura recibe las solicitudes HTTP de alquileres
type RentalHandler struct {
	service *RentalService
}

func NewRentalHandler(service *RentalService) *RentalHandler {
	return &RentalHandler{
		service: service,
	}
}

// Convertir los errores del servicio en códigos HTTP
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

// Responder con un error en formato JSON
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// Listar el historial, con filtros opcionales por libro o cliente
func (h *RentalHandler) GetHistory(c *gin.Context) {
	rentals, err := h.service.GetHistory(c.Query("bookId"), c.Query("clientId"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// Listar los alquileres activos
func (h *RentalHandler) GetActive(c *gin.Context) {
	rentals, err := h.service.GetActive()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// Listar los alquileres atrasados
func (h *RentalHandler) GetOverdue(c *gin.Context) {
	rentals, err := h.service.GetOverdue()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rentals)
}

// Obtener un alquiler por su identificador
func (h *RentalHandler) GetByID(c *gin.Context) {
	rental, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rental)
}

// Registrar un alquiler nuevo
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

// Registrar la devolución de un alquiler
func (h *RentalHandler) Return(c *gin.Context) {
	rental, err := h.service.Return(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rental)
}

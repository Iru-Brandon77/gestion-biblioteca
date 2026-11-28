package books

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Esta estructura recibe las solicitudes HTTP de libros
type BookHandler struct {
	service *BookService
}

func NewBookHandler(service *BookService) *BookHandler {
	return &BookHandler{
		service: service,
	}
}

// Convertir los errores del servicio en códigos HTTP
func errorStatus(err error) int {
	switch {
	case errors.Is(err, ErrBookNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrDuplicateBook), errors.Is(err, ErrBookHasRentals),
		errors.Is(err, ErrNoCopies), errors.Is(err, ErrNoRentedCopies):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidBook), errors.Is(err, ErrInvalidStock):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// Responder con un error en formato JSON
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// Listar todos los libros
func (h *BookHandler) GetAll(c *gin.Context) {
	books, err := h.service.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, books)
}

// Obtener un libro por su identificador
func (h *BookHandler) GetByID(c *gin.Context) {
	book, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, book)
}

// Registrar un libro nuevo
func (h *BookHandler) Create(c *gin.Context) {
	var input BookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos del libro no válidos"})
		return
	}
	book, err := h.service.Create(input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, book)
}

// Actualizar los datos de un libro
func (h *BookHandler) Update(c *gin.Context) {
	var input BookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos del libro no válidos"})
		return
	}
	book, err := h.service.Update(c.Param("id"), input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, book)
}

// Eliminar un libro
func (h *BookHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

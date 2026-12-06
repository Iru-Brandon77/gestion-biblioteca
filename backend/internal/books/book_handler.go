package books

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BookManager es la interfaz con las operaciones que el handler necesita.
// El handler depende de ella y no de la implementación concreta del servicio.
type BookManager interface {
	GetAll() ([]Book, error)
	GetByID(id string) (Book, error)
	Create(input BookInput) (Book, error)
	Update(id string, input BookInput) (Book, error)
	Delete(id string) error
}

// BookHandler recibe las peticiones HTTP de libros y responde en JSON.
type BookHandler struct {
	service BookManager
}

// NewBookHandler crea el handler con el servicio de libros.
func NewBookHandler(service BookManager) *BookHandler {
	return &BookHandler{
		service: service,
	}
}

// errorStatus traduce cada error del servicio a su código HTTP:
// 404 no encontrado, 409 conflicto, 400 datos inválidos y 500 lo demás.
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

// respondError envía el error como {"error": "mensaje"} con su código HTTP.
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// GetAll responde GET /api/books con todos los libros.
func (h *BookHandler) GetAll(c *gin.Context) {
	books, err := h.service.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, books)
}

// GetByID responde GET /api/books/:id con un solo libro.
func (h *BookHandler) GetByID(c *gin.Context) {
	book, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, book)
}

// Create responde POST /api/books y devuelve 201 con el libro creado.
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

// Update responde PUT /api/books/:id con el libro actualizado.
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

// Delete responde DELETE /api/books/:id con 204 si se eliminó.
func (h *BookHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

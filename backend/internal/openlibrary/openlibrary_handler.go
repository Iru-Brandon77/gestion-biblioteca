package openlibrary

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BookLookup es la interfaz con las dos consultas que ofrece Open Library.
// En las pruebas se puede reemplazar por una implementación falsa.
type BookLookup interface {
	LookupByISBN(ctx context.Context, isbn string) (BookData, error)
	SearchByTitle(ctx context.Context, title string) ([]BookData, error)
}

// OpenLibraryHandler recibe las consultas de autocompletado de libros.
type OpenLibraryHandler struct {
	client BookLookup
}

// NewOpenLibraryHandler crea el handler con cualquier implementación de BookLookup.
func NewOpenLibraryHandler(client BookLookup) *OpenLibraryHandler {
	return &OpenLibraryHandler{
		client: client,
	}
}

// errorStatus traduce los errores: 400 consulta inválida, 404 sin resultados
// y 503 cuando Open Library no responde.
func errorStatus(err error) int {
	switch {
	case errors.Is(err, ErrInvalidQuery):
		return http.StatusBadRequest
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrUnavailable):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// respondError envía el error como {"error": "mensaje"} con su código HTTP.
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// Lookup responde GET /api/openlibrary/lookup con ?isbn= o ?title=.
// Si llegan los dos, se usa el ISBN.
func (h *OpenLibraryHandler) Lookup(c *gin.Context) {
	isbn := c.Query("isbn")
	title := c.Query("title")
	switch {
	case isbn != "":
		book, err := h.client.LookupByISBN(c.Request.Context(), isbn)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, []BookData{book})
	case title != "":
		books, err := h.client.SearchByTitle(c.Request.Context(), title)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, books)
	default:
		respondError(c, fmt.Errorf("%w: envía isbn o title", ErrInvalidQuery))
	}
}

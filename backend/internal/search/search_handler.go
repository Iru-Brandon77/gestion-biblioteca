package search

import (
	"errors"
	"net/http"
	"time"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
	"github.com/gin-gonic/gin"
)

// BookLister es una interfaz de un solo método: la búsqueda solo lee libros.
type BookLister interface {
	GetAll() ([]books.Book, error)
}

// ClientLister permite a la búsqueda leer la lista de clientes.
type ClientLister interface {
	GetAll() ([]clients.Client, error)
}

// RentalLister permite al resumen leer la lista de alquileres.
type RentalLister interface {
	GetAll() ([]rentals.Rental, error)
}

// SearchHandler recibe las búsquedas de libros y clientes y el resumen del inventario.
type SearchHandler struct {
	bookService   BookLister
	clientService ClientLister
	rentalService RentalLister
}

// NewSearchHandler crea el handler con las tres fuentes de datos.
func NewSearchHandler(bookService BookLister, clientService ClientLister, rentalService RentalLister) *SearchHandler {
	return &SearchHandler{
		bookService:   bookService,
		clientService: clientService,
		rentalService: rentalService,
	}
}

// respondError envía 400 si el filtro no es válido y 500 en otro caso.
func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrInvalidFilter) {
		status = http.StatusBadRequest
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

// SearchBooks responde GET /api/books/search.
// Parámetros opcionales: q, availability, genre, sortBy y order.
func (h *SearchHandler) SearchBooks(c *gin.Context) {
	list, err := h.bookService.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	result, err := FindBooks(list, books.BookFilter{
		Query:        c.Query("q"),
		Availability: c.Query("availability"),
		Genre:        c.Query("genre"),
		SortBy:       c.Query("sortBy"),
		Order:        c.Query("order"),
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// SearchClients responde GET /api/clients/search?q= con los clientes que coinciden.
func (h *SearchHandler) SearchClients(c *gin.Context) {
	list, err := h.clientService.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, FindClients(list, c.Query("q")))
}

// Summary responde GET /api/books/summary con el resumen del inventario.
func (h *SearchHandler) Summary(c *gin.Context) {
	bookList, err := h.bookService.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	rentalList, err := h.rentalService.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, SummarizeInventory(bookList, rentalList, time.Now()))
}

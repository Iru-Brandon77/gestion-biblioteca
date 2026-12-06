package clients

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ClientManager es la interfaz con las operaciones que el handler necesita.
// El handler depende de ella y no de la implementación concreta del servicio.
type ClientManager interface {
	GetAll() ([]Client, error)
	GetByID(id string) (Client, error)
	Create(input ClientInput) (Client, error)
	Update(id string, input ClientInput) (Client, error)
}

// ClientHandler recibe las peticiones HTTP de clientes y responde en JSON.
type ClientHandler struct {
	service ClientManager
}

// NewClientHandler crea el handler con el servicio de clientes.
func NewClientHandler(service ClientManager) *ClientHandler {
	return &ClientHandler{
		service: service,
	}
}

// errorStatus traduce cada error del servicio a su código HTTP:
// 404 no encontrado, 409 cédula repetida, 400 datos inválidos y 500 lo demás.
func errorStatus(err error) int {
	switch {
	case errors.Is(err, ErrClientNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrDuplicateClient):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidClient):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// respondError envía el error como {"error": "mensaje"} con su código HTTP.
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// GetAll responde GET /api/clients con todos los clientes.
func (h *ClientHandler) GetAll(c *gin.Context) {
	clients, err := h.service.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, clients)
}

// GetByID responde GET /api/clients/:id con un solo cliente.
func (h *ClientHandler) GetByID(c *gin.Context) {
	client, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, client)
}

// Create responde POST /api/clients y devuelve 201 con el cliente creado.
func (h *ClientHandler) Create(c *gin.Context) {
	var input ClientInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos del cliente no válidos"})
		return
	}
	client, err := h.service.Create(input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, client)
}

// Update responde PUT /api/clients/:id con el cliente actualizado.
func (h *ClientHandler) Update(c *gin.Context) {
	var input ClientInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos del cliente no válidos"})
		return
	}
	client, err := h.service.Update(c.Param("id"), input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, client)
}

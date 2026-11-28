package clients

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Esta estructura recibe las solicitudes HTTP de clientes
type ClientHandler struct {
	service *ClientService
}

func NewClientHandler(service *ClientService) *ClientHandler {
	return &ClientHandler{
		service: service,
	}
}

// Convertir los errores del servicio en códigos HTTP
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

// Responder con un error en formato JSON
func respondError(c *gin.Context, err error) {
	c.JSON(errorStatus(err), gin.H{"error": err.Error()})
}

// Listar todos los clientes
func (h *ClientHandler) GetAll(c *gin.Context) {
	clients, err := h.service.GetAll()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, clients)
}

// Obtener un cliente por su identificador
func (h *ClientHandler) GetByID(c *gin.Context) {
	client, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, client)
}

// Registrar un cliente nuevo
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

// Actualizar los datos de un cliente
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

package clients

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// Errores comunes del módulo de clientes
var (
	ErrClientNotFound  = errors.New("cliente no encontrado")
	ErrDuplicateClient = errors.New("ya existe un cliente con esa cédula")
	ErrInvalidClient   = errors.New("datos del cliente no válidos")
)

// Struct para los datos recibidos para crear o editar un cliente
type ClientInput struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	IDNumber  string `json:"idNumber"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

// Esta estructura contiene la lógica de negocio de los clientes
type ClientService struct {
	repository *ClientRepository
}

func NewClientService(repository *ClientRepository) *ClientService {
	return &ClientService{
		repository: repository,
	}
}

// Revisar que el texto tenga solo números
func onlyDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Validar una cédula ecuatoriana con su dígito verificador
func isValidIDNumber(idNumber string) bool {
	if len(idNumber) != 10 || !onlyDigits(idNumber) {
		return false
	}
	province := int(idNumber[0]-'0')*10 + int(idNumber[1]-'0')
	if province < 1 || (province > 24 && province != 30) {
		return false
	}
	if idNumber[2]-'0' >= 6 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		digit := int(idNumber[i] - '0')
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	check := (10 - sum%10) % 10
	return check == int(idNumber[9]-'0')
}

// Validar que el correo tenga un formato correcto
func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && strings.Contains(email, ".")
}

// Validar un celular ecuatoriano de 10 dígitos que empieza con 09
func isValidPhone(phone string) bool {
	return len(phone) == 10 && strings.HasPrefix(phone, "09") && onlyDigits(phone)
}

// Limpiar los espacios de los datos recibidos
func cleanInput(input ClientInput) ClientInput {
	return ClientInput{
		FirstName: strings.TrimSpace(input.FirstName),
		LastName:  strings.TrimSpace(input.LastName),
		IDNumber:  strings.TrimSpace(input.IDNumber),
		Email:     strings.ToLower(strings.TrimSpace(input.Email)),
		Phone:     strings.TrimSpace(input.Phone),
	}
}

// Validación de los datos de un cliente
func validateClientInput(input ClientInput) error {
	if input.FirstName == "" || input.LastName == "" {
		return fmt.Errorf("%w: nombres y apellidos son obligatorios", ErrInvalidClient)
	}
	if !isValidIDNumber(input.IDNumber) {
		return fmt.Errorf("%w: la cédula no es válida", ErrInvalidClient)
	}
	if !isValidEmail(input.Email) {
		return fmt.Errorf("%w: el correo no tiene un formato correcto", ErrInvalidClient)
	}
	if !isValidPhone(input.Phone) {
		return fmt.Errorf("%w: el celular debe tener 10 dígitos y empezar con 09", ErrInvalidClient)
	}
	return nil
}

// Generación de identificador único para cada cliente
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Obtener todos los clientes
func (s *ClientService) GetAll() ([]Client, error) {
	return s.repository.GetAll()
}

// Obtener un cliente por su identificador
func (s *ClientService) GetByID(id string) (Client, error) {
	clients, err := s.repository.GetAll()
	if err != nil {
		return Client{}, err
	}
	for _, client := range clients {
		if client.ID == id {
			return client, nil
		}
	}
	return Client{}, ErrClientNotFound
}

// Registrar un cliente
func (s *ClientService) Create(input ClientInput) (Client, error) {
	input = cleanInput(input)
	if err := validateClientInput(input); err != nil {
		return Client{}, err
	}
	clients, err := s.repository.GetAll()
	if err != nil {
		return Client{}, err
	}
	for _, existing := range clients {
		if existing.IDNumber == input.IDNumber {
			return Client{}, ErrDuplicateClient
		}
	}
	id, err := generateID()
	if err != nil {
		return Client{}, err
	}
	newClient := Client{
		ID:           id,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		IDNumber:     input.IDNumber,
		Email:        input.Email,
		Phone:        input.Phone,
		RegisteredAt: time.Now(),
	}
	updatedClients := append(clients, newClient)
	if err := s.repository.SaveAll(updatedClients); err != nil {
		return Client{}, err
	}
	return newClient, nil
}

// Actualizar los datos de un cliente
func (s *ClientService) Update(id string, input ClientInput) (Client, error) {
	input = cleanInput(input)
	if err := validateClientInput(input); err != nil {
		return Client{}, err
	}
	clients, err := s.repository.GetAll()
	if err != nil {
		return Client{}, err
	}
	index := -1
	for i, client := range clients {
		if client.ID == id {
			index = i
			continue
		}
		if client.IDNumber == input.IDNumber {
			return Client{}, ErrDuplicateClient
		}
	}
	if index == -1 {
		return Client{}, ErrClientNotFound
	}
	updatedClient := Client{
		ID:           clients[index].ID,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		IDNumber:     input.IDNumber,
		Email:        input.Email,
		Phone:        input.Phone,
		RegisteredAt: clients[index].RegisteredAt,
	}
	updatedClients := append([]Client{}, clients...)
	updatedClients[index] = updatedClient
	if err := s.repository.SaveAll(updatedClients); err != nil {
		return Client{}, err
	}
	return updatedClient, nil
}

// Función para filtrar clientes
func FilterClients(clients []Client, predicate func(Client) bool) []Client {
	result := make([]Client, 0)
	for _, client := range clients {
		if predicate(client) {
			result = append(result, client)
		}
	}
	return result
}

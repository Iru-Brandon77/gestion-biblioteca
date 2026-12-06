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

// Errores del módulo de clientes. El handler los traduce a códigos HTTP.
var (
	ErrClientNotFound  = errors.New("cliente no encontrado")
	ErrDuplicateClient = errors.New("ya existe un cliente con esa cédula")
	ErrInvalidClient   = errors.New("datos del cliente no válidos")
)

// ClientInput son los datos que llegan en el cuerpo JSON para crear o editar un cliente.
type ClientInput struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	IDNumber  string `json:"idNumber"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

// ClientStore es la interfaz que el servicio usa para leer y guardar clientes.
// Cualquier almacenamiento con estos dos métodos sirve.
type ClientStore interface {
	GetAll() ([]Client, error)
	SaveAll(clients []Client) error
}

// ClientService contiene las reglas de negocio de los clientes.
// Su repositorio es privado y solo se usa desde sus métodos.
type ClientService struct {
	repository ClientStore
}

// NewClientService crea el servicio con cualquier almacenamiento que cumpla ClientStore.
func NewClientService(repository ClientStore) *ClientService {
	return &ClientService{
		repository: repository,
	}
}

// onlyDigits indica si el texto no está vacío y tiene solo números.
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

// isValidIDNumber valida una cédula ecuatoriana: 10 dígitos, provincia válida
// y dígito verificador calculado con el algoritmo de módulo 10.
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
	// Los dígitos en posición par se multiplican por 2; si pasan de 9, se les resta 9.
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
	// El verificador es lo que falta para llegar a la siguiente decena.
	check := (10 - sum%10) % 10
	return check == int(idNumber[9]-'0')
}

// isValidEmail revisa el formato del correo con el paquete net/mail.
func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && strings.Contains(email, ".")
}

// isValidPhone acepta celulares ecuatorianos de 10 dígitos que empiezan con 09.
func isValidPhone(phone string) bool {
	return len(phone) == 10 && strings.HasPrefix(phone, "09") && onlyDigits(phone)
}

// cleanInput quita espacios sobrantes y pasa el correo a minúsculas.
func cleanInput(input ClientInput) ClientInput {
	return ClientInput{
		FirstName: strings.TrimSpace(input.FirstName),
		LastName:  strings.TrimSpace(input.LastName),
		IDNumber:  strings.TrimSpace(input.IDNumber),
		Email:     strings.ToLower(strings.TrimSpace(input.Email)),
		Phone:     strings.TrimSpace(input.Phone),
	}
}

// validateClientInput revisa nombres, cédula, correo y celular.
// Devuelve ErrInvalidClient con el detalle del campo que falló.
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

// generateID crea un identificador aleatorio de 32 caracteres hexadecimales.
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GetAll devuelve todos los clientes registrados.
func (s *ClientService) GetAll() ([]Client, error) {
	return s.repository.GetAll()
}

// GetByID busca un cliente por su id o devuelve ErrClientNotFound.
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

// Create limpia y valida los datos, evita cédulas repetidas y guarda el cliente.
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

// Update cambia los datos de un cliente y conserva su fecha de registro.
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

// FilterClients devuelve una lista nueva con los clientes que cumplen el criterio.
func FilterClients(clients []Client, predicate func(Client) bool) []Client {
	result := make([]Client, 0)
	for _, client := range clients {
		if predicate(client) {
			result = append(result, client)
		}
	}
	return result
}

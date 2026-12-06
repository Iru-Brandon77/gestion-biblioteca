package rentals

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
)

// Errores del módulo de alquileres. El handler los traduce a códigos HTTP.
var (
	ErrRentalNotFound  = errors.New("alquiler no encontrado")
	ErrInvalidRental   = errors.New("datos del alquiler no válidos")
	ErrAlreadyReturned = errors.New("este alquiler ya fue devuelto")
)

// Formato de fecha que se recibe en el JSON: AAAA-MM-DD.
const dateLayout = "2006-01-02"

// RentalInput son los datos que llegan en el cuerpo JSON para registrar un alquiler.
type RentalInput struct {
	BookID   string `json:"bookId"`
	ClientID string `json:"clientId"`
	DueDate  string `json:"dueDate"`
}

// RentalStore es la interfaz que el servicio usa para leer y guardar alquileres.
type RentalStore interface {
	GetAll() ([]Rental, error)
	SaveAll(rentals []Rental) error
}

// BookInventory es lo único que los alquileres necesitan del módulo de libros:
// consultar libros y mover copias del stock.
type BookInventory interface {
	GetAll() ([]books.Book, error)
	TakeCopy(id string) (books.Book, error)
	ReturnCopy(id string) (books.Book, error)
}

// ClientFinder es lo único que los alquileres necesitan del módulo de clientes.
type ClientFinder interface {
	GetAll() ([]clients.Client, error)
	GetByID(id string) (clients.Client, error)
}

// RentalService contiene las reglas de negocio de los alquileres.
// Depende de interfaces, no de los servicios concretos de libros y clientes.
type RentalService struct {
	repository    RentalStore
	bookService   BookInventory
	clientService ClientFinder
}

// NewRentalService crea el servicio con sus tres dependencias.
func NewRentalService(repository RentalStore, bookService BookInventory, clientService ClientFinder) *RentalService {
	return &RentalService{
		repository:    repository,
		bookService:   bookService,
		clientService: clientService,
	}
}

// parseDueDate convierte "AAAA-MM-DD" en las 23:59:59 de ese día.
// Rechaza formatos incorrectos y fechas anteriores a hoy.
func parseDueDate(value string, now time.Time) (time.Time, error) {
	date, err := time.ParseInLocation(dateLayout, strings.TrimSpace(value), now.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: la fecha límite debe tener el formato AAAA-MM-DD", ErrInvalidRental)
	}
	dueDate := date.Add(24*time.Hour - time.Second)
	if dueDate.Before(now) {
		return time.Time{}, fmt.Errorf("%w: la fecha límite no puede ser anterior a hoy", ErrInvalidRental)
	}
	return dueDate, nil
}

// IsOverdue indica si un alquiler sigue activo y ya pasó su fecha límite.
func IsOverdue(rental Rental, now time.Time) bool {
	return rental.Status == StatusActive && now.After(rental.DueDate)
}

// FilterRentals devuelve una lista nueva con los alquileres que cumplen el criterio.
func FilterRentals(rentals []Rental, predicate func(Rental) bool) []Rental {
	result := make([]Rental, 0)
	for _, rental := range rentals {
		if predicate(rental) {
			result = append(result, rental)
		}
	}
	return result
}

// generateID crea un identificador aleatorio de 32 caracteres hexadecimales.
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GetAll devuelve los alquileres tal como están guardados.
func (s *RentalService) GetAll() ([]Rental, error) {
	return s.repository.GetAll()
}

// addDetails agrega a cada alquiler el título del libro y el nombre del cliente
// usando mapas por id para no recorrer las listas en cada alquiler.
func addDetails(rentals []Rental, bookTitles map[string]string, clientNames map[string]string) []RentalDetail {
	result := make([]RentalDetail, 0, len(rentals))
	for _, rental := range rentals {
		result = append(result, RentalDetail{
			Rental:     rental,
			BookTitle:  bookTitles[rental.BookID],
			ClientName: clientNames[rental.ClientID],
		})
	}
	return result
}

// findWithDetails filtra los alquileres con el criterio recibido
// y les agrega los datos del libro y del cliente.
func (s *RentalService) findWithDetails(predicate func(Rental) bool) ([]RentalDetail, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return nil, err
	}
	bookList, err := s.bookService.GetAll()
	if err != nil {
		return nil, err
	}
	clientList, err := s.clientService.GetAll()
	if err != nil {
		return nil, err
	}
	bookTitles := make(map[string]string, len(bookList))
	for _, book := range bookList {
		bookTitles[book.ID] = book.Title
	}
	clientNames := make(map[string]string, len(clientList))
	for _, client := range clientList {
		clientNames[client.ID] = client.FirstName + " " + client.LastName
	}
	return addDetails(FilterRentals(rentals, predicate), bookTitles, clientNames), nil
}

// GetHistory devuelve todos los alquileres; bookID y clientID vacíos no filtran.
func (s *RentalService) GetHistory(bookID string, clientID string) ([]RentalDetail, error) {
	return s.findWithDetails(func(rental Rental) bool {
		return (bookID == "" || rental.BookID == bookID) &&
			(clientID == "" || rental.ClientID == clientID)
	})
}

// GetActive devuelve los alquileres que todavía no se devuelven.
func (s *RentalService) GetActive() ([]RentalDetail, error) {
	return s.findWithDetails(func(rental Rental) bool {
		return rental.Status == StatusActive
	})
}

// GetOverdue devuelve los alquileres activos que ya pasaron su fecha límite.
func (s *RentalService) GetOverdue() ([]RentalDetail, error) {
	now := time.Now()
	return s.findWithDetails(func(rental Rental) bool {
		return IsOverdue(rental, now)
	})
}

// GetByID busca un alquiler por su id o devuelve ErrRentalNotFound.
func (s *RentalService) GetByID(id string) (Rental, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return Rental{}, err
	}
	for _, rental := range rentals {
		if rental.ID == id {
			return rental, nil
		}
	}
	return Rental{}, ErrRentalNotFound
}

// Rent valida la fecha y el cliente, descuenta una copia y guarda el alquiler.
// Si no se puede guardar, devuelve la copia para no dejar el stock incorrecto.
func (s *RentalService) Rent(input RentalInput) (Rental, error) {
	now := time.Now()
	dueDate, err := parseDueDate(input.DueDate, now)
	if err != nil {
		return Rental{}, err
	}
	if _, err := s.clientService.GetByID(input.ClientID); err != nil {
		return Rental{}, err
	}
	rentals, err := s.repository.GetAll()
	if err != nil {
		return Rental{}, err
	}
	id, err := generateID()
	if err != nil {
		return Rental{}, err
	}
	if _, err := s.bookService.TakeCopy(input.BookID); err != nil {
		return Rental{}, err
	}
	newRental := Rental{
		ID:         id,
		BookID:     input.BookID,
		ClientID:   input.ClientID,
		RentedAt:   now,
		DueDate:    dueDate,
		ReturnedAt: nil,
		Status:     StatusActive,
	}
	updatedRentals := append(rentals, newRental)
	if err := s.repository.SaveAll(updatedRentals); err != nil {
		// Revertir: la copia ya se había descontado del libro.
		s.bookService.ReturnCopy(input.BookID)
		return Rental{}, err
	}
	return newRental, nil
}

// Return marca el alquiler como devuelto y suma la copia al libro.
// Un alquiler ya devuelto no se puede devolver otra vez.
func (s *RentalService) Return(id string) (Rental, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return Rental{}, err
	}
	index := -1
	for i, rental := range rentals {
		if rental.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		return Rental{}, ErrRentalNotFound
	}
	if rentals[index].Status == StatusReturned {
		return Rental{}, ErrAlreadyReturned
	}
	if _, err := s.bookService.ReturnCopy(rentals[index].BookID); err != nil {
		return Rental{}, err
	}
	now := time.Now()
	returnedRental := rentals[index]
	returnedRental.ReturnedAt = &now
	returnedRental.Status = StatusReturned
	updatedRentals := append([]Rental{}, rentals...)
	updatedRentals[index] = returnedRental
	if err := s.repository.SaveAll(updatedRentals); err != nil {
		// Revertir: la copia ya se había sumado al libro.
		s.bookService.TakeCopy(returnedRental.BookID)
		return Rental{}, err
	}
	return returnedRental, nil
}

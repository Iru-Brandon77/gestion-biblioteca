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

// Errores comunes del módulo de alquileres
var (
	ErrRentalNotFound  = errors.New("alquiler no encontrado")
	ErrInvalidRental   = errors.New("datos del alquiler no válidos")
	ErrAlreadyReturned = errors.New("este alquiler ya fue devuelto")
)

// Formato de fecha que se recibe desde la interfaz
const dateLayout = "2006-01-02"

// Struct para los datos recibidos para registrar un alquiler
type RentalInput struct {
	BookID   string `json:"bookId"`
	ClientID string `json:"clientId"`
	DueDate  string `json:"dueDate"`
}

// Esta estructura contiene la lógica de negocio de los alquileres
type RentalService struct {
	repository    *RentalRepository
	bookService   *books.BookService
	clientService *clients.ClientService
}

func NewRentalService(repository *RentalRepository, bookService *books.BookService, clientService *clients.ClientService) *RentalService {
	return &RentalService{
		repository:    repository,
		bookService:   bookService,
		clientService: clientService,
	}
}

// Convertir la fecha límite al final de ese día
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

// Revisar si un alquiler activo ya pasó su fecha límite
func IsOverdue(rental Rental, now time.Time) bool {
	return rental.Status == StatusActive && now.After(rental.DueDate)
}

// Función para filtrar alquileres
func FilterRentals(rentals []Rental, predicate func(Rental) bool) []Rental {
	result := make([]Rental, 0)
	for _, rental := range rentals {
		if predicate(rental) {
			result = append(result, rental)
		}
	}
	return result
}

// Generación de identificador único para cada alquiler
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Obtener el historial de alquileres, opcionalmente por libro o por cliente
func (s *RentalService) GetHistory(bookID string, clientID string) ([]Rental, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return nil, err
	}
	return FilterRentals(rentals, func(rental Rental) bool {
		return (bookID == "" || rental.BookID == bookID) &&
			(clientID == "" || rental.ClientID == clientID)
	}), nil
}

// Obtener los alquileres que todavía no se devuelven
func (s *RentalService) GetActive() ([]Rental, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return nil, err
	}
	return FilterRentals(rentals, func(rental Rental) bool {
		return rental.Status == StatusActive
	}), nil
}

// Obtener los alquileres que ya pasaron su fecha límite
func (s *RentalService) GetOverdue() ([]Rental, error) {
	rentals, err := s.repository.GetAll()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return FilterRentals(rentals, func(rental Rental) bool {
		return IsOverdue(rental, now)
	}), nil
}

// Obtener un alquiler por su identificador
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

// Registrar un alquiler y descontar una copia del stock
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
		s.bookService.ReturnCopy(input.BookID)
		return Rental{}, err
	}
	return newRental, nil
}

// Registrar la devolución de un libro y sumar la copia al stock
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
		s.bookService.TakeCopy(returnedRental.BookID)
		return Rental{}, err
	}
	return returnedRental, nil
}

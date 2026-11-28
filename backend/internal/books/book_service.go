package books

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Libreria de errores comúnes del Módulo de libros
var (
	ErrBookNotFound   = errors.New("book not found")
	ErrDuplicateBook  = errors.New("duplicate book")
	ErrInvalidBook    = errors.New("invalid book")
	ErrBookHasRentals = errors.New("can not deleted this book because it has rentals")
	ErrInvalidStock   = errors.New("The total quantity cannot be less than the number of items rented.")
	ErrNoCopies       = errors.New("no hay copias disponibles de este libro")
	ErrNoRentedCopies = errors.New("este libro no tiene copias alquiladas")
)

// Struct para los datos recibidos para crear o editar un libro
type BookInput struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	Year        int    `json:"year"`
	Genre       string `json:"genre"`
	ISBN        string `json:"isbn"`
	TotalCopies int    `json:"totalCopies"`
}

// Esta función contiene la lógica de negocio de los libros
type BookService struct {
	repository *BookRepository
}

func NewBookService(repository *BookRepository) *BookService {
	return &BookService{
		repository: repository,
	}
}

// Validación de los datos de un libro
func validateBookInput(input BookInput) error {
	if strings.TrimSpace(input.Title) == "" ||
		strings.TrimSpace(input.Author) == "" ||
		strings.TrimSpace(input.Genre) == "" {
		return fmt.Errorf("%w: título, autor y género son obligatorios", ErrInvalidBook)
	}
	if input.Year <= 0 {
		return fmt.Errorf("%w: el año debe ser mayor a cero", ErrInvalidBook)
	}
	if input.TotalCopies <= 0 {
		return fmt.Errorf("%w: debe existir al menos una copia", ErrInvalidBook)
	}
	return nil
}

// Generación de identificador único para cada libro
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Comparación de dos libros para detectar duplicados
func isDuplicate(existing Book, input BookInput) bool {
	sameTitle := strings.EqualFold(
		strings.TrimSpace(existing.Title),
		strings.TrimSpace(input.Title),
	)
	sameAuthor := strings.EqualFold(
		strings.TrimSpace(existing.Author),
		strings.TrimSpace(input.Author),
	)
	sameISBN := input.ISBN != "" &&
		existing.ISBN != "" &&
		strings.EqualFold(
			strings.TrimSpace(existing.ISBN),
			strings.TrimSpace(input.ISBN),
		)
	return sameISBN || (sameTitle && sameAuthor)
}

// Obtener todos los libros
func (s *BookService) GetAll() ([]Book, error) {
	return s.repository.GetAll()
}

// Obtener un libro por un identificador
func (s *BookService) GetByID(id string) (Book, error) {
	books, err := s.repository.GetAll()
	if err != nil {
		return Book{}, err
	}
	for _, book := range books {
		if book.ID == id {
			return book, nil
		}
	}
	return Book{}, ErrBookNotFound
}

// Registrar un libro
func (s *BookService) Create(input BookInput) (Book, error) {
	if err := validateBookInput(input); err != nil {
		return Book{}, err
	}

	books, err := s.repository.GetAll()
	if err != nil {
		return Book{}, err
	}

	for _, existing := range books {
		if isDuplicate(existing, input) {
			return Book{}, ErrDuplicateBook
		}
	}
	id, err := generateID()
	if err != nil {
		return Book{}, err
	}

	newBook := Book{
		ID:              id,
		Title:           strings.TrimSpace(input.Title),
		Author:          strings.TrimSpace(input.Author),
		Year:            input.Year,
		Genre:           strings.TrimSpace(input.Genre),
		ISBN:            strings.TrimSpace(input.ISBN),
		TotalCopies:     input.TotalCopies,
		AvailableCopies: input.TotalCopies,
		CreatedAt:       time.Now(),
	}
	updateBooks := append(books, newBook)
	if err := s.repository.SaveAll(updateBooks); err != nil {
		return Book{}, err
	}
	return newBook, nil
}

// Actualizar un libro
func (s *BookService) Update(id string, input BookInput) (Book, error) {
	if err := validateBookInput(input); err != nil {
		return Book{}, err
	}
	books, err := s.repository.GetAll()
	if err != nil {
		return Book{}, err
	}
	index := -1
	for i, book := range books {
		if book.ID == id {
			index = i
			continue
		}
		if isDuplicate(book, input) {
			return Book{}, ErrDuplicateBook
		}
	}
	if index == -1 {
		return Book{}, ErrBookNotFound
	}
	currentBook := books[index]
	rentedCopies := currentBook.TotalCopies - currentBook.AvailableCopies

	if input.TotalCopies < rentedCopies {
		return Book{}, ErrInvalidStock
	}

	updatedBook := Book{
		ID:              currentBook.ID,
		Title:           strings.TrimSpace(input.Title),
		Author:          strings.TrimSpace(input.Author),
		Year:            input.Year,
		Genre:           strings.TrimSpace(input.Genre),
		ISBN:            strings.TrimSpace(input.ISBN),
		TotalCopies:     input.TotalCopies,
		AvailableCopies: input.TotalCopies - rentedCopies,
		CreatedAt:       currentBook.CreatedAt,
	}
	updateBooks := append([]Book{}, books...)
	updateBooks[index] = updatedBook
	if err := s.repository.SaveAll(updateBooks); err != nil {
		return Book{}, err
	}
	return updatedBook, nil
}

// Eliminar un libro
func (s *BookService) Delete(id string) error {
	books, err := s.repository.GetAll()
	if err != nil {
		return err
	}
	updatedBooks := make([]Book, 0, len(books))
	found := false
	for _, book := range books {
		if book.ID == id {
			found = true
			if book.AvailableCopies < book.TotalCopies {
				return ErrBookHasRentals
			}
			continue
		}
		updatedBooks = append(updatedBooks, book)
	}
	if !found {
		return ErrBookNotFound
	}
	return s.repository.SaveAll(updatedBooks)
}

// Calcular la nueva cantidad de copias disponibles sin modificar el libro original
func changeAvailableCopies(book Book, change int) (Book, error) {
	newAvailable := book.AvailableCopies + change
	if newAvailable < 0 {
		return Book{}, ErrNoCopies
	}
	if newAvailable > book.TotalCopies {
		return Book{}, ErrNoRentedCopies
	}
	updatedBook := book
	updatedBook.AvailableCopies = newAvailable
	return updatedBook, nil
}

// Sumar o restar copias disponibles de un libro y guardar el cambio
func (s *BookService) updateAvailableCopies(id string, change int) (Book, error) {
	books, err := s.repository.GetAll()
	if err != nil {
		return Book{}, err
	}
	for i, book := range books {
		if book.ID != id {
			continue
		}
		updatedBook, err := changeAvailableCopies(book, change)
		if err != nil {
			return Book{}, err
		}
		updatedBooks := append([]Book{}, books...)
		updatedBooks[i] = updatedBook
		if err := s.repository.SaveAll(updatedBooks); err != nil {
			return Book{}, err
		}
		return updatedBook, nil
	}
	return Book{}, ErrBookNotFound
}

// Descontar una copia cuando se alquila un libro
func (s *BookService) TakeCopy(id string) (Book, error) {
	return s.updateAvailableCopies(id, -1)
}

// Sumar una copia cuando se devuelve un libro
func (s *BookService) ReturnCopy(id string) (Book, error) {
	return s.updateAvailableCopies(id, 1)
}

// Funcion para filtrar libros
func FilterBooks(books []Book, predicate func(Book) bool) []Book {
	result := make([]Book, 0)
	for _, book := range books {
		if predicate(book) {
			result = append(result, book)
		}
	}
	return result
}

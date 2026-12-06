package books

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Errores del módulo de libros. El handler los traduce a códigos HTTP.
var (
	ErrBookNotFound   = errors.New("libro no encontrado")
	ErrDuplicateBook  = errors.New("ya existe un libro con ese título y autor, o con ese ISBN")
	ErrInvalidBook    = errors.New("datos del libro no válidos")
	ErrBookHasRentals = errors.New("no se puede eliminar el libro porque tiene copias alquiladas")
	ErrInvalidStock   = errors.New("el total de copias no puede ser menor que las copias alquiladas")
	ErrNoCopies       = errors.New("no hay copias disponibles de este libro")
	ErrNoRentedCopies = errors.New("este libro no tiene copias alquiladas")
)

// BookInput son los datos que llegan en el cuerpo JSON para crear o editar un libro.
type BookInput struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	Year        int    `json:"year"`
	Genre       string `json:"genre"`
	ISBN        string `json:"isbn"`
	TotalCopies int    `json:"totalCopies"`
}

// BookStore es la interfaz que el servicio usa para leer y guardar libros.
// Así el servicio no depende del archivo JSON y se puede cambiar por una base de datos.
type BookStore interface {
	GetAll() ([]Book, error)
	SaveAll(books []Book) error
}

// BookService contiene las reglas de negocio de los libros.
// Su campo es privado: los demás paquetes solo usan sus métodos públicos.
type BookService struct {
	repository BookStore
}

// NewBookService crea el servicio con cualquier almacenamiento que cumpla BookStore.
func NewBookService(repository BookStore) *BookService {
	return &BookService{
		repository: repository,
	}
}

// validateBookInput revisa los campos obligatorios, el año y las copias.
// Devuelve ErrInvalidBook con el detalle del problema.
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

// generateID crea un identificador aleatorio de 32 caracteres hexadecimales.
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// isDuplicate considera repetido un libro con el mismo ISBN,
// o con el mismo título y autor sin importar mayúsculas.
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

// GetAll devuelve todos los libros registrados.
func (s *BookService) GetAll() ([]Book, error) {
	return s.repository.GetAll()
}

// GetByID busca un libro por su id o devuelve ErrBookNotFound.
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

// Create valida los datos, evita duplicados y guarda el libro nuevo.
// Al crearlo, todas sus copias quedan disponibles.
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

// Update cambia los datos de un libro sin perder las copias que están alquiladas.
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
	// Las copias alquiladas se conservan; solo cambia cuántas quedan disponibles.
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

// Delete quita un libro del inventario.
// No lo permite si alguna de sus copias está alquilada.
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

// changeAvailableCopies suma o resta copias sobre una copia del libro.
// No deja bajar de 0 ni pasar del total de copias.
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

// updateAvailableCopies aplica el cambio de copias a un libro y guarda la lista.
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

// TakeCopy descuenta una copia disponible cuando se alquila el libro.
func (s *BookService) TakeCopy(id string) (Book, error) {
	return s.updateAvailableCopies(id, -1)
}

// ReturnCopy suma una copia disponible cuando se devuelve el libro.
func (s *BookService) ReturnCopy(id string) (Book, error) {
	return s.updateAvailableCopies(id, 1)
}

// FilterBooks devuelve una lista nueva con los libros que cumplen el criterio.
func FilterBooks(books []Book, predicate func(Book) bool) []Book {
	result := make([]Book, 0)
	for _, book := range books {
		if predicate(book) {
			result = append(result, book)
		}
	}
	return result
}

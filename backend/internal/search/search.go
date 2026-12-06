package search

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/clients"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
)

// ErrInvalidFilter se devuelve cuando un parámetro de la búsqueda no es válido.
var ErrInvalidFilter = errors.New("filtro no válido")

// Valores permitidos en los filtros de la URL.
const (
	AvailabilityAll       = ""
	AvailabilityAvailable = "available"
	AvailabilityRented    = "rented"
	OrderAsc              = "asc"
	OrderDesc             = "desc"
)

// Quitar tildes para que "garcia" encuentre "García"
var accentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
)

// normalize pasa el texto a minúsculas y sin tildes para compararlo.
func normalize(text string) string {
	return accentReplacer.Replace(strings.ToLower(strings.TrimSpace(text)))
}

// containsAny indica si alguno de los textos contiene la búsqueda ya normalizada.
func containsAny(query string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(normalize(value), query) {
			return true
		}
	}
	return false
}

// allOf combina varios criterios en uno que exige que se cumplan todos.
// Es genérica: sirve para libros, clientes o cualquier tipo.
func allOf[T any](predicates ...func(T) bool) func(T) bool {
	return func(item T) bool {
		for _, predicate := range predicates {
			if !predicate(item) {
				return false
			}
		}
		return true
	}
}

// bookMatchesText crea un criterio que busca el texto en título, autor o ISBN.
// Un texto vacío acepta todos los libros.
func bookMatchesText(query string) func(books.Book) bool {
	query = normalize(query)
	return func(book books.Book) bool {
		return query == "" || containsAny(query, book.Title, book.Author, book.ISBN)
	}
}

// bookMatchesAvailability crea un criterio por disponibilidad:
// "available" tiene copias libres y "rented" tiene alguna alquilada.
func bookMatchesAvailability(availability string) func(books.Book) bool {
	return func(book books.Book) bool {
		switch availability {
		case AvailabilityAvailable:
			return book.AvailableCopies > 0
		case AvailabilityRented:
			return book.AvailableCopies < book.TotalCopies
		default:
			return true
		}
	}
}

// bookMatchesGenre crea un criterio que compara el género sin tildes ni mayúsculas.
func bookMatchesGenre(genre string) func(books.Book) bool {
	genre = normalize(genre)
	return func(book books.Book) bool {
		return genre == "" || normalize(book.Genre) == genre
	}
}

// bookLessFunc elige cómo comparar dos libros según sortBy: title, author o year.
func bookLessFunc(sortBy string) (func(a, b books.Book) bool, error) {
	switch sortBy {
	case "", "title":
		return func(a, b books.Book) bool { return normalize(a.Title) < normalize(b.Title) }, nil
	case "author":
		return func(a, b books.Book) bool { return normalize(a.Author) < normalize(b.Author) }, nil
	case "year":
		return func(a, b books.Book) bool { return a.Year < b.Year }, nil
	default:
		return nil, fmt.Errorf("%w: sortBy debe ser title, author o year", ErrInvalidFilter)
	}
}

// SortBooks ordena una copia de la lista en orden asc o desc.
// La lista original no se modifica.
func SortBooks(list []books.Book, sortBy string, order string) ([]books.Book, error) {
	less, err := bookLessFunc(sortBy)
	if err != nil {
		return nil, err
	}
	if order != "" && order != OrderAsc && order != OrderDesc {
		return nil, fmt.Errorf("%w: order debe ser asc o desc", ErrInvalidFilter)
	}
	sorted := append([]books.Book{}, list...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if order == OrderDesc {
			return less(sorted[j], sorted[i])
		}
		return less(sorted[i], sorted[j])
	})
	return sorted, nil
}

// FindBooks valida los filtros, aplica todos los criterios juntos y ordena el resultado.
func FindBooks(list []books.Book, filter books.BookFilter) ([]books.Book, error) {
	if filter.Availability != AvailabilityAll &&
		filter.Availability != AvailabilityAvailable &&
		filter.Availability != AvailabilityRented {
		return nil, fmt.Errorf("%w: availability debe ser available o rented", ErrInvalidFilter)
	}
	matches := books.FilterBooks(list, allOf(
		bookMatchesText(filter.Query),
		bookMatchesAvailability(filter.Availability),
		bookMatchesGenre(filter.Genre),
	))
	return SortBooks(matches, filter.SortBy, filter.Order)
}

// clientMatchesText crea un criterio que busca en nombres, apellidos o cédula.
func clientMatchesText(query string) func(clients.Client) bool {
	query = normalize(query)
	return func(client clients.Client) bool {
		return query == "" || containsAny(query,
			client.FirstName, client.LastName, client.IDNumber,
			client.FirstName+" "+client.LastName)
	}
}

// FindClients filtra los clientes por texto y los ordena por apellido.
func FindClients(list []clients.Client, query string) []clients.Client {
	matches := clients.FilterClients(list, clientMatchesText(query))
	sort.SliceStable(matches, func(i, j int) bool {
		return normalize(matches[i].LastName) < normalize(matches[j].LastName)
	})
	return matches
}

// Reduce recorre la lista y acumula un solo resultado con la función combine.
// Es genérica: la lista y el resultado pueden ser de tipos distintos.
func Reduce[T any, R any](list []T, initial R, combine func(R, T) R) R {
	result := initial
	for _, item := range list {
		result = combine(result, item)
	}
	return result
}

// InventorySummary es el resumen que devuelve GET /api/books/summary.
type InventorySummary struct {
	TotalBooks      int `json:"totalBooks"`
	TotalCopies     int `json:"totalCopies"`
	AvailableCopies int `json:"availableCopies"`
	RentedCopies    int `json:"rentedCopies"`
	ActiveRentals   int `json:"activeRentals"`
	OverdueRentals  int `json:"overdueRentals"`
}

// SummarizeInventory suma copias con un Reduce sobre los libros
// y cuenta activos y vencidos con otro Reduce sobre los alquileres.
func SummarizeInventory(bookList []books.Book, rentalList []rentals.Rental, now time.Time) InventorySummary {
	summary := Reduce(bookList, InventorySummary{}, func(acc InventorySummary, book books.Book) InventorySummary {
		acc.TotalBooks++
		acc.TotalCopies += book.TotalCopies
		acc.AvailableCopies += book.AvailableCopies
		acc.RentedCopies += book.TotalCopies - book.AvailableCopies
		return acc
	})
	return Reduce(rentalList, summary, func(acc InventorySummary, rental rentals.Rental) InventorySummary {
		if rental.Status == rentals.StatusActive {
			acc.ActiveRentals++
		}
		if rentals.IsOverdue(rental, now) {
			acc.OverdueRentals++
		}
		return acc
	})
}

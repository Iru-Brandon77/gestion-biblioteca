package search

import (
	"testing"
	"time"

	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/books"
	"github.com/Iru-Brandon77/gestion-biblioteca/backend/internal/rentals"
)

// Probar que Reduce suma todos los elementos
func TestReduce(t *testing.T) {
	total := Reduce([]int{1, 2, 3, 4}, 0, func(acc int, n int) int { return acc + n })
	if total != 10 {
		t.Fatalf("se esperaba 10 y se obtuvo %d", total)
	}
}

// Probar el resumen del inventario con datos conocidos
func TestSummarizeInventory(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	bookList := []books.Book{
		{ID: "1", TotalCopies: 3, AvailableCopies: 1},
		{ID: "2", TotalCopies: 2, AvailableCopies: 2},
	}
	rentalList := []rentals.Rental{
		{Status: rentals.StatusActive, DueDate: now.Add(24 * time.Hour)},
		{Status: rentals.StatusActive, DueDate: now.Add(-24 * time.Hour)},
		{Status: rentals.StatusReturned, DueDate: now.Add(-48 * time.Hour)},
	}
	expected := InventorySummary{
		TotalBooks: 2, TotalCopies: 5, AvailableCopies: 3, RentedCopies: 2,
		ActiveRentals: 2, OverdueRentals: 1,
	}
	if summary := SummarizeInventory(bookList, rentalList, now); summary != expected {
		t.Fatalf("se esperaba %+v y se obtuvo %+v", expected, summary)
	}
}

// Probar la búsqueda sin tildes y el orden por año
func TestFindBooks(t *testing.T) {
	bookList := []books.Book{
		{Title: "Cien años de soledad", Author: "Gabriel García Márquez", Year: 1967, TotalCopies: 1, AvailableCopies: 1},
		{Title: "Crónica de una muerte anunciada", Author: "Gabriel García Márquez", Year: 1981, TotalCopies: 1, AvailableCopies: 0},
		{Title: "Rayuela", Author: "Julio Cortázar", Year: 1963, TotalCopies: 1, AvailableCopies: 1},
	}
	result, err := FindBooks(bookList, books.BookFilter{Query: "garcia", SortBy: "year", Order: "desc"})
	if err != nil || len(result) != 2 || result[0].Year != 1981 {
		t.Fatalf("resultado inesperado: %+v, %v", result, err)
	}
	if _, err := FindBooks(bookList, books.BookFilter{Availability: "x"}); err == nil {
		t.Fatal("se esperaba un error por el filtro no válido")
	}
}

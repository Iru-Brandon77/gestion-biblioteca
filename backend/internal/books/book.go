package books

import "time"

// Book representa un libro del inventario y sus copias.
type Book struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Author          string    `json:"author"`
	Year            int       `json:"year"`
	Genre           string    `json:"genre"`
	ISBN            string    `json:"isbn"`
	TotalCopies     int       `json:"totalCopies"`
	AvailableCopies int       `json:"availableCopies"`
	CreatedAt       time.Time `json:"createdAt"`
}

// BookFilter agrupa los criterios de búsqueda que llegan por la URL.
type BookFilter struct {
	Query        string
	Availability string
	Genre        string
	SortBy       string
	Order        string
}

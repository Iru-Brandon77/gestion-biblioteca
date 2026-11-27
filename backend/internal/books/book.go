package books

import "time"

// Esta estructura representa a un libro del inventrario
type Book struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Author          string    `json:"author"`
	Year            int       `json:"year"`
	Genre           string    `json:"genre"`
	ISBN            string    `json:"isbn"`
	TotalCopies     int       `json:"totalCopies"`
	AvaliableCopies int       `json:"avaliableCopies"`
	CreatedAt       time.Time `json:"createdAt"`
}

// Esta estructura nos permite filtrar los libros
type BookFilter struct {
	Query        string
	Availability string
	SortBy       string
}

package rentals

import "time"

// Estados posibles de un alquiler.
const (
	StatusActive   = "activo"
	StatusReturned = "devuelto"
)

// Rental representa el alquiler de un libro a un cliente.
// ReturnedAt es nil mientras el libro no se devuelve.
type Rental struct {
	ID         string     `json:"id"`
	BookID     string     `json:"bookId"`
	ClientID   string     `json:"clientId"`
	RentedAt   time.Time  `json:"rentedAt"`
	DueDate    time.Time  `json:"dueDate"`
	ReturnedAt *time.Time `json:"returnedAt"`
	Status     string     `json:"status"`
}

// RentalDetail agrega al alquiler el título del libro y el nombre del cliente.
type RentalDetail struct {
	Rental
	BookTitle  string `json:"bookTitle"`
	ClientName string `json:"clientName"`
}

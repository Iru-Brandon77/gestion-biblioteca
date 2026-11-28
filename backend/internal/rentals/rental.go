package rentals

import "time"

// Estados posibles de un alquiler
const (
	StatusActive   = "activo"
	StatusReturned = "devuelto"
)

// Esta estructura representa el alquiler de un libro a un cliente
type Rental struct {
	ID         string     `json:"id"`
	BookID     string     `json:"bookId"`
	ClientID   string     `json:"clientId"`
	RentedAt   time.Time  `json:"rentedAt"`
	DueDate    time.Time  `json:"dueDate"`
	ReturnedAt *time.Time `json:"returnedAt"`
	Status     string     `json:"status"`
}

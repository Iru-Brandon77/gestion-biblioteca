package clients

import "time"

// Client representa a una persona registrada que puede alquilar libros.
type Client struct {
	ID           string    `json:"id"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	IDNumber     string    `json:"idNumber"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RegisteredAt time.Time `json:"registeredAt"`
}

package clients

import "time"

// Esta estructura representa a un cliente de la biblioteca
type Client struct {
	ID           string    `json:"id"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	IDNumber     string    `json:"idNumber"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RegisteredAt time.Time `json:"registeredAt"`
}

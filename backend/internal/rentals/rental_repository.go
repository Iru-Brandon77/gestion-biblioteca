package rentals

import (
	"encoding/json"
	"os"
	"sync"
)

type RentalRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewRentalRepository(filePath string) *RentalRepository {
	return &RentalRepository{
		filePath: filePath,
	}
}

// Función para leer todos los alquileres
func (r *RentalRepository) GetAll() ([]Rental, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Rental{}, nil
		}
		return nil, err
	}
	var rentals []Rental
	if err := json.Unmarshal(data, &rentals); err != nil {
		return nil, err
	}
	return rentals, nil
}

// Función para guardar todos los alquileres
func (r *RentalRepository) SaveAll(rentals []Rental) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(rentals, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

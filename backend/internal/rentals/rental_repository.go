package rentals

import (
	"encoding/json"
	"os"
	"sync"
)

// RentalRepository guarda los alquileres en un archivo JSON.
// Sus campos son privados: solo se accede a ellos con GetAll y SaveAll.
type RentalRepository struct {
	filePath string
	mutex    sync.RWMutex
}

// NewRentalRepository crea el repositorio que usa el archivo indicado.
func NewRentalRepository(filePath string) *RentalRepository {
	return &RentalRepository{
		filePath: filePath,
	}
}

// GetAll lee todos los alquileres del archivo.
// Si el archivo todavía no existe, devuelve una lista vacía.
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

// SaveAll reemplaza el contenido del archivo con la lista recibida.
// El mutex evita que dos peticiones escriban al mismo tiempo.
func (r *RentalRepository) SaveAll(rentals []Rental) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(rentals, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

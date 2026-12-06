package clients

import (
	"encoding/json"
	"os"
	"sync"
)

// ClientRepository guarda los clientes en un archivo JSON.
// Sus campos son privados: solo se accede a ellos con GetAll y SaveAll.
type ClientRepository struct {
	filePath string
	mutex    sync.RWMutex
}

// NewClientRepository crea el repositorio que usa el archivo indicado.
func NewClientRepository(filePath string) *ClientRepository {
	return &ClientRepository{
		filePath: filePath,
	}
}

// GetAll lee todos los clientes del archivo.
// Si el archivo todavía no existe, devuelve una lista vacía.
func (r *ClientRepository) GetAll() ([]Client, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Client{}, nil
		}
		return nil, err
	}
	var clients []Client
	if err := json.Unmarshal(data, &clients); err != nil {
		return nil, err
	}
	return clients, nil
}

// SaveAll reemplaza el contenido del archivo con la lista recibida.
// El mutex evita que dos peticiones escriban al mismo tiempo.
func (r *ClientRepository) SaveAll(clients []Client) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(clients, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

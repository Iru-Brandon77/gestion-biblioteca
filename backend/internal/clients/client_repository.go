package clients

import (
	"encoding/json"
	"os"
	"sync"
)

type ClientRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewClientRepository(filePath string) *ClientRepository {
	return &ClientRepository{
		filePath: filePath,
	}
}

// Función para leer todos los clientes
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

// Función para guardar todos los clientes
func (r *ClientRepository) SaveAll(clients []Client) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(clients, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

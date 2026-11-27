package books

import (
	"encoding/json"
	"os"
	"sync"
)

type BookRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewBookRepository(filePath string) *BookRepository {
	return &BookRepository{
		filePath: filePath,
	}
}

// Función para leer todos los libros
func (r *BookRepository) GetAll() ([]Book, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Book{}, nil
		}
		return nil, err
	}
	var books []Book
	if err := json.Unmarshal(data, &books); err != nil {
		return nil, err
	}
	return books, nil
}

// Funcion para guardar todos los libros
func (r *BookRepository) SaveAll(books []Book) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(books, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

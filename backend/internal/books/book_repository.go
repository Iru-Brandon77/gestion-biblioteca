package books

import (
	"encoding/json"
	"os"
	"sync"
)

// BookRepository guarda los libros en un archivo JSON.
// Sus campos son privados: solo se accede a ellos con GetAll y SaveAll.
type BookRepository struct {
	filePath string
	mutex    sync.RWMutex
}

// NewBookRepository crea el repositorio que usa el archivo indicado.
func NewBookRepository(filePath string) *BookRepository {
	return &BookRepository{
		filePath: filePath,
	}
}

// GetAll lee todos los libros del archivo.
// Si el archivo todavía no existe, devuelve una lista vacía.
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

// SaveAll reemplaza el contenido del archivo con la lista recibida.
// El mutex evita que dos peticiones escriban al mismo tiempo.
func (r *BookRepository) SaveAll(books []Book) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	data, err := json.MarshalIndent(books, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

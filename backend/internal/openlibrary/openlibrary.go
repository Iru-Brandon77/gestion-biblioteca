package openlibrary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Errores del módulo de Open Library. El handler los traduce a códigos HTTP.
var (
	ErrInvalidQuery = errors.New("consulta no válida")
	ErrNotFound     = errors.New("no se encontraron libros en Open Library")
	ErrUnavailable  = errors.New("no se pudo consultar Open Library; ingresa los datos a mano")
)

// DefaultBaseURL es la dirección pública de Open Library.
const DefaultBaseURL = "https://openlibrary.org"

// BookData son los datos que se usan para autocompletar el registro de un libro.
type BookData struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	ISBN   string `json:"isbn"`
}

// searchDoc es un resultado de la búsqueda de Open Library (uso interno).
type searchDoc struct {
	Title            string   `json:"title"`
	AuthorName       []string `json:"author_name"`
	FirstPublishYear int      `json:"first_publish_year"`
	ISBN             []string `json:"isbn"`
}

// searchResponse es la respuesta completa de la búsqueda (uso interno).
type searchResponse struct {
	Docs []searchDoc `json:"docs"`
}

// Client hace las consultas a Open Library.
// Sus campos son privados y se configuran solo con NewClient.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient crea el cliente con la URL base y un tiempo máximo de espera.
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// CleanISBN quita guiones y espacios de un ISBN.
func CleanISBN(isbn string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(isbn))
}

// IsValidISBN acepta 10 o 13 dígitos; en el ISBN-10 el último puede ser X.
func IsValidISBN(isbn string) bool {
	if len(isbn) != 10 && len(isbn) != 13 {
		return false
	}
	for i, r := range isbn {
		isLastX := len(isbn) == 10 && i == 9 && (r == 'X' || r == 'x')
		if (r < '0' || r > '9') && !isLastX {
			return false
		}
	}
	return true
}

// pickISBN prefiere el primer ISBN-13 de la lista; si no hay, usa el primero.
func pickISBN(isbns []string) string {
	for _, isbn := range isbns {
		if len(isbn) == 13 {
			return isbn
		}
	}
	if len(isbns) > 0 {
		return isbns[0]
	}
	return ""
}

// toBookData convierte un resultado de Open Library en BookData.
// Toma el primer autor y, si no se pasó un ISBN, elige uno de la lista.
func toBookData(doc searchDoc, isbn string) BookData {
	author := ""
	if len(doc.AuthorName) > 0 {
		author = doc.AuthorName[0]
	}
	if isbn == "" {
		isbn = pickISBN(doc.ISBN)
	}
	return BookData{
		Title:  doc.Title,
		Author: author,
		Year:   doc.FirstPublishYear,
		ISBN:   isbn,
	}
}

// mapDocs aplica la misma transformación a todos los resultados (función map).
func mapDocs(docs []searchDoc, transform func(searchDoc) BookData) []BookData {
	result := make([]BookData, 0, len(docs))
	for _, doc := range docs {
		result = append(result, transform(doc))
	}
	return result
}

// search hace la petición HTTP a /search.json.
// Cualquier falla de red o respuesta inválida se informa como ErrUnavailable.
func (c *Client) search(ctx context.Context, params url.Values) ([]searchDoc, error) {
	params.Set("fields", "title,author_name,first_publish_year,isbn")
	endpoint := c.baseURL + "/search.json?" + params.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "gestion-biblioteca/1.0 (proyecto universitario)")
	response, err := c.httpClient.Do(request)
	if err != nil {
		log.Printf("Open Library no respondió: %v", err)
		return nil, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		log.Printf("Open Library respondió con el código %d", response.StatusCode)
		return nil, ErrUnavailable
	}
	var data searchResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		log.Printf("Open Library envió una respuesta no válida: %v", err)
		return nil, ErrUnavailable
	}
	if len(data.Docs) == 0 {
		return nil, ErrNotFound
	}
	return data.Docs, nil
}

// LookupByISBN limpia y valida el ISBN y devuelve el primer resultado.
func (c *Client) LookupByISBN(ctx context.Context, isbn string) (BookData, error) {
	isbn = CleanISBN(isbn)
	if !IsValidISBN(isbn) {
		return BookData{}, fmt.Errorf("%w: el ISBN debe tener 10 o 13 dígitos", ErrInvalidQuery)
	}
	docs, err := c.search(ctx, url.Values{"isbn": {isbn}, "limit": {"1"}})
	if err != nil {
		return BookData{}, err
	}
	return toBookData(docs[0], isbn), nil
}

// SearchByTitle busca por título y devuelve hasta 5 opciones.
func (c *Client) SearchByTitle(ctx context.Context, title string) ([]BookData, error) {
	title = strings.TrimSpace(title)
	if len(title) < 2 {
		return nil, fmt.Errorf("%w: el título debe tener al menos 2 letras", ErrInvalidQuery)
	}
	docs, err := c.search(ctx, url.Values{"title": {title}, "limit": {"5"}})
	if err != nil {
		return nil, err
	}
	return mapDocs(docs, func(doc searchDoc) BookData {
		return toBookData(doc, "")
	}), nil
}

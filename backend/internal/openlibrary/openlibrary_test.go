package openlibrary

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Respuesta real de Open Library para el ISBN de Rayuela (recortada)
const rayuelaResponse = `{"numFound":1,"docs":[{"author_name":["Julio Cortázar"],"first_publish_year":1963,"isbn":["8489666156","9788432221552"],"title":"Rayuela"}]}`

// Crear un servidor de prueba que responde siempre lo mismo
func fakeServer(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
}

// Probar la búsqueda por ISBN con una respuesta correcta
func TestLookupByISBN(t *testing.T) {
	server := fakeServer(http.StatusOK, rayuelaResponse)
	defer server.Close()
	client := NewClient(server.URL, time.Second)

	book, err := client.LookupByISBN(context.Background(), "978-84-322-2155-2")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	expected := BookData{Title: "Rayuela", Author: "Julio Cortázar", Year: 1963, ISBN: "9788432221552"}
	if book != expected {
		t.Fatalf("se esperaba %+v y se obtuvo %+v", expected, book)
	}
}

// Probar los casos de error
func TestLookupErrors(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		isbn     string
		expected error
	}{
		{"ISBN inválido", http.StatusOK, rayuelaResponse, "123", ErrInvalidQuery},
		{"sin resultados", http.StatusOK, `{"numFound":0,"docs":[]}`, "9780000000001", ErrNotFound},
		{"servidor con error", http.StatusInternalServerError, "", "9788432221552", ErrUnavailable},
		{"respuesta dañada", http.StatusOK, "no es json", "9788432221552", ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := fakeServer(tc.status, tc.body)
			defer server.Close()
			client := NewClient(server.URL, time.Second)
			_, err := client.LookupByISBN(context.Background(), tc.isbn)
			if !errors.Is(err, tc.expected) {
				t.Fatalf("se esperaba %v y se obtuvo %v", tc.expected, err)
			}
		})
	}
}

// Probar que una respuesta lenta termina por timeout
func TestLookupTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer server.Close()
	client := NewClient(server.URL, 50*time.Millisecond)
	_, err := client.LookupByISBN(context.Background(), "9788432221552")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("se esperaba ErrUnavailable y se obtuvo %v", err)
	}
}

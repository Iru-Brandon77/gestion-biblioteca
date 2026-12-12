import { request, requestList } from "./api";

// Book es un libro tal como lo devuelve el backend.
export type Book = {
  id: string;
  title: string;
  author: string;
  year: number;
  genre: string;
  isbn: string;
  totalCopies: number;
  availableCopies: number;
  createdAt: string;
};

// BookInput son los datos que se envían para crear o editar un libro.
export type BookInput = {
  title: string;
  author: string;
  year: number;
  genre: string;
  isbn: string;
  totalCopies: number;
};

// BookFilters son los filtros de la búsqueda de libros.
export type BookFilters = {
  q: string;
  availability: string;
  genre: string;
  sortBy: string;
  order: string;
};

// Summary es el resumen del inventario.
export type Summary = {
  totalBooks: number;
  totalCopies: number;
  availableCopies: number;
  rentedCopies: number;
  activeRentals: number;
  overdueRentals: number;
};

// getBooks trae todos los libros. GET /api/books
export function getBooks() {
  return requestList<Book>("/books");
}

// getBook trae un solo libro por su id. GET /api/books/:id
export function getBook(id: string) {
  return request<Book>("/books/" + id);
}

// createBook registra un libro nuevo. POST /api/books
export function createBook(input: BookInput) {
  return request<Book>("/books", "POST", input);
}

// updateBook guarda los cambios de un libro. PUT /api/books/:id
export function updateBook(id: string, input: BookInput) {
  return request<Book>("/books/" + id, "PUT", input);
}

// deleteBook elimina un libro. DELETE /api/books/:id
export function deleteBook(id: string) {
  return request<null>("/books/" + id, "DELETE");
}

// searchBooks busca libros con filtros y orden. GET /api/books/search
export function searchBooks(filters: BookFilters) {
  const params = new URLSearchParams(filters);
  return requestList<Book>("/books/search?" + params.toString());
}

// getSummary trae el resumen del inventario. GET /api/books/summary
export function getSummary() {
  return request<Summary>("/books/summary");
}

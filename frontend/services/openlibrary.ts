import { requestList } from "./api";

// BookData son los datos de un libro encontrados en Open Library.
export type BookData = {
  title: string;
  author: string;
  year: number;
  isbn: string;
};

// lookupByIsbn busca un libro por ISBN. GET /api/openlibrary/lookup?isbn=
export function lookupByIsbn(isbn: string) {
  const params = new URLSearchParams({ isbn: isbn });
  return requestList<BookData>("/openlibrary/lookup?" + params.toString());
}

// lookupByTitle busca libros por título. GET /api/openlibrary/lookup?title=
export function lookupByTitle(title: string) {
  const params = new URLSearchParams({ title: title });
  return requestList<BookData>("/openlibrary/lookup?" + params.toString());
}

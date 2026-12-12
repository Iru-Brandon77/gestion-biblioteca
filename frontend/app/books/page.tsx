"use client";

import { useEffect, useState } from "react";
import BookForm from "@/components/BookForm";
import BookTable from "@/components/BookTable";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import { getErrorMessage } from "@/services/api";
import {
  Book,
  BookFilters,
  BookInput,
  createBook,
  deleteBook,
  getBook,
  searchBooks,
  updateBook,
} from "@/services/books";

// Filtros vacíos: traen todos los libros ordenados por título.
const emptyFilters: BookFilters = {
  q: "",
  availability: "",
  genre: "",
  sortBy: "title",
  order: "asc",
};

// BooksPage es la pantalla de libros: buscar, crear, editar y eliminar.
export default function BooksPage() {
  const [books, setBooks] = useState<Book[]>([]);
  const [filters, setFilters] = useState<BookFilters>(emptyFilters);
  const [editing, setEditing] = useState<Book | null>(null);
  const [formKey, setFormKey] = useState(0); // al cambiarlo, el formulario se reinicia
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  // loadBooks pide al backend los libros que cumplen los filtros.
  async function loadBooks(currentFilters: BookFilters) {
    setLoading(true);
    try {
      setBooks(await searchBooks(currentFilters));
    } catch (err) {
      setError(getErrorMessage(err));
    }
    setLoading(false);
  }

  // Al abrir la página se cargan todos los libros una sola vez.
  useEffect(() => {
    loadBooks(emptyFilters);
  }, []);

  // handleFilterChange guarda el valor de cada filtro.
  function handleFilterChange(
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>,
  ) {
    setFilters({ ...filters, [event.target.name]: event.target.value });
  }

  // handleSearch aplica los filtros al enviar el formulario de búsqueda.
  function handleSearch(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    loadBooks(filters);
  }

  // handleClear borra los filtros y vuelve a mostrar todos los libros.
  function handleClear() {
    setFilters(emptyFilters);
    setError("");
    setSuccess("");
    loadBooks(emptyFilters);
  }

  // handleSave crea un libro nuevo o guarda los cambios del que se está editando.
  async function handleSave(input: BookInput) {
    setError("");
    setSuccess("");
    try {
      if (editing) {
        await updateBook(editing.id, input);
        setSuccess("Libro actualizado correctamente");
      } else {
        await createBook(input);
        setSuccess("Libro registrado correctamente");
      }
      setEditing(null);
      setFormKey(formKey + 1);
      loadBooks(filters);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleEdit pide el libro al backend y lo pone en el formulario.
  async function handleEdit(book: Book) {
    setError("");
    setSuccess("");
    try {
      setEditing(await getBook(book.id));
      setFormKey(formKey + 1);
      window.scrollTo(0, 0);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleCancel sale del modo edición y limpia el formulario.
  function handleCancel() {
    setEditing(null);
    setFormKey(formKey + 1);
  }

  // handleDelete elimina un libro después de pedir confirmación.
  async function handleDelete(book: Book) {
    if (!window.confirm(`¿Eliminar el libro "${book.title}"?`)) {
      return;
    }
    setError("");
    setSuccess("");
    try {
      await deleteBook(book.id);
      setSuccess("Libro eliminado correctamente");
      loadBooks(filters);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  return (
    <>
      <h1 className="text-2xl font-bold">Libros</h1>

      <Message text={error} type="error" />
      <Message text={success} type="success" />

      <BookForm key={formKey} book={editing} onSave={handleSave} onCancel={handleCancel} />

      <form
        onSubmit={handleSearch}
        className="flex flex-col gap-3 rounded border border-gray-200 bg-white p-4"
      >
        <h2 className="text-lg font-semibold">Buscar libros</h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
          <Field label="Título, autor o ISBN" name="q" value={filters.q} onChange={handleFilterChange} />
          <Field label="Género" name="genre" value={filters.genre} onChange={handleFilterChange} />
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Disponibilidad
            <select
              name="availability"
              value={filters.availability}
              onChange={handleFilterChange}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
            >
              <option value="">Todos</option>
              <option value="available">Con copias disponibles</option>
              <option value="rented">Con copias alquiladas</option>
            </select>
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Ordenar por
            <select
              name="sortBy"
              value={filters.sortBy}
              onChange={handleFilterChange}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
            >
              <option value="title">Título</option>
              <option value="author">Autor</option>
              <option value="year">Año</option>
            </select>
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Orden
            <select
              name="order"
              value={filters.order}
              onChange={handleFilterChange}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
            >
              <option value="asc">Ascendente</option>
              <option value="desc">Descendente</option>
            </select>
          </label>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button type="submit">Buscar</Button>
          <Button variant="secondary" onClick={handleClear}>
            Limpiar
          </Button>
        </div>
      </form>

      {loading ? (
        <p className="text-sm text-gray-600">Cargando libros...</p>
      ) : (
        <BookTable books={books} onEdit={handleEdit} onDelete={handleDelete} />
      )}
    </>
  );
}

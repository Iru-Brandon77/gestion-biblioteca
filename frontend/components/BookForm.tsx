"use client";

import { useState } from "react";
import Button from "./Button";
import Field from "./Field";
import OpenLibrarySearch from "./OpenLibrarySearch";
import { Book, BookInput } from "@/services/books";
import { BookData } from "@/services/openlibrary";

type BookFormProps = {
  book: Book | null; // libro que se está editando, o null si es uno nuevo
  onSave: (input: BookInput) => void;
  onCancel: () => void;
};

// BookForm es el formulario para crear o editar un libro.
export default function BookForm({ book, onSave, onCancel }: BookFormProps) {
  // Los números se guardan como texto porque así los entrega el <input>.
  const [form, setForm] = useState({
    title: book ? book.title : "",
    author: book ? book.author : "",
    year: book ? String(book.year) : "",
    genre: book ? book.genre : "",
    isbn: book ? book.isbn : "",
    totalCopies: book ? String(book.totalCopies) : "1",
  });

  // handleChange guarda en el estado lo que se escribe en cada campo.
  function handleChange(event: React.ChangeEvent<HTMLInputElement>) {
    setForm({ ...form, [event.target.name]: event.target.value });
  }

  // handlePick llena el formulario con los datos elegidos de Open Library.
  function handlePick(data: BookData) {
    setForm({
      ...form,
      title: data.title,
      author: data.author,
      year: String(data.year),
      isbn: data.isbn,
    });
  }

  // handleSubmit convierte los números y entrega los datos a la página.
  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSave({
      title: form.title,
      author: form.author,
      year: Number(form.year),
      genre: form.genre,
      isbn: form.isbn,
      totalCopies: Number(form.totalCopies),
    });
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-col gap-4 rounded border border-gray-200 bg-white p-4"
    >
      <h2 className="text-lg font-semibold">
        {book ? "Editar libro" : "Nuevo libro"}
      </h2>

      <OpenLibrarySearch onPick={handlePick} />

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field label="Título" name="title" value={form.title} onChange={handleChange} required />
        <Field label="Autor" name="author" value={form.author} onChange={handleChange} required />
        <Field label="Año" name="year" type="number" value={form.year} onChange={handleChange} required />
        <Field label="Género" name="genre" value={form.genre} onChange={handleChange} required />
        <Field label="ISBN" name="isbn" value={form.isbn} onChange={handleChange} />
        <Field label="Total de copias" name="totalCopies" type="number" value={form.totalCopies} onChange={handleChange} required />
      </div>

      <div className="flex flex-wrap gap-2">
        <Button type="submit">{book ? "Guardar cambios" : "Registrar libro"}</Button>
        {book && (
          <Button variant="secondary" onClick={onCancel}>
            Cancelar
          </Button>
        )}
      </div>
    </form>
  );
}

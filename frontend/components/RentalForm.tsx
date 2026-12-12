"use client";

import { useState } from "react";
import Button from "./Button";
import Field from "./Field";
import { Book } from "@/services/books";
import { Client } from "@/services/clients";
import { RentalInput } from "@/services/rentals";

type RentalFormProps = {
  books: Book[];
  clients: Client[];
  onSave: (input: RentalInput) => void;
};

// RentalForm es el formulario para registrar un alquiler:
// se elige el libro, el cliente y la fecha límite de devolución.
export default function RentalForm({ books, clients, onSave }: RentalFormProps) {
  const [form, setForm] = useState<RentalInput>({
    bookId: "",
    clientId: "",
    dueDate: "",
  });

  // Solo se pueden alquilar los libros que tienen copias disponibles.
  const availableBooks = books.filter((book) => book.availableCopies > 0);

  // handleChange guarda en el estado el valor de cada campo o lista.
  function handleChange(
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>,
  ) {
    setForm({ ...form, [event.target.name]: event.target.value });
  }

  // handleSubmit entrega los datos del formulario a la página.
  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSave(form);
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-col gap-4 rounded border border-gray-200 bg-white p-4"
    >
      <h2 className="text-lg font-semibold">Nuevo alquiler</h2>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
          Libro
          <select
            name="bookId"
            value={form.bookId}
            onChange={handleChange}
            required
            className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
          >
            <option value="">Selecciona un libro</option>
            {availableBooks.map((book) => (
              <option key={book.id} value={book.id}>
                {book.title} ({book.availableCopies} disponibles)
              </option>
            ))}
          </select>
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
          Cliente
          <select
            name="clientId"
            value={form.clientId}
            onChange={handleChange}
            required
            className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
          >
            <option value="">Selecciona un cliente</option>
            {clients.map((client) => (
              <option key={client.id} value={client.id}>
                {client.firstName} {client.lastName} ({client.idNumber})
              </option>
            ))}
          </select>
        </label>

        <Field label="Fecha límite" name="dueDate" type="date" value={form.dueDate} onChange={handleChange} required />
      </div>

      <div>
        <Button type="submit">Registrar alquiler</Button>
      </div>
    </form>
  );
}

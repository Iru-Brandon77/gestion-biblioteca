"use client";

import { useEffect, useState } from "react";
import Button from "@/components/Button";
import Message from "@/components/Message";
import RentalForm from "@/components/RentalForm";
import RentalTable from "@/components/RentalTable";
import { getErrorMessage } from "@/services/api";
import { Book, getBooks } from "@/services/books";
import { Client, getClients } from "@/services/clients";
import {
  createRental,
  getActiveRentals,
  getOverdueRentals,
  getRental,
  getRentals,
  Rental,
  RentalDetail,
  RentalInput,
  returnRental,
} from "@/services/rentals";
import { formatDate } from "@/utils/format";

// Filters son los filtros de la lista: qué alquileres ver y de qué libro o cliente.
type Filters = {
  view: string; // "all" = historial, "active" = activos, "overdue" = vencidos
  bookId: string;
  clientId: string;
};

const emptyFilters: Filters = { view: "all", bookId: "", clientId: "" };

// RentalsPage es la pantalla de alquileres: registrar, listar, ver detalle y devolver.
export default function RentalsPage() {
  const [rentals, setRentals] = useState<RentalDetail[]>([]);
  const [books, setBooks] = useState<Book[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [filters, setFilters] = useState<Filters>(emptyFilters);
  const [detail, setDetail] = useState<Rental | null>(null);
  const [formKey, setFormKey] = useState(0); // al cambiarlo, el formulario se reinicia
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  // loadRentals pide los alquileres según la vista elegida.
  // Los filtros de libro y cliente solo aplican al historial.
  async function loadRentals(currentFilters: Filters) {
    setLoading(true);
    try {
      if (currentFilters.view === "active") {
        setRentals(await getActiveRentals());
      } else if (currentFilters.view === "overdue") {
        setRentals(await getOverdueRentals());
      } else {
        setRentals(await getRentals(currentFilters.bookId, currentFilters.clientId));
      }
    } catch (err) {
      setError(getErrorMessage(err));
    }
    setLoading(false);
  }

  // loadOptions trae los libros y clientes para las listas desplegables.
  async function loadOptions() {
    try {
      setBooks(await getBooks());
      setClients(await getClients());
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // Al abrir la página se cargan los alquileres, los libros y los clientes.
  useEffect(() => {
    loadRentals(emptyFilters);
    loadOptions();
  }, []);

  // handleFilterChange guarda el valor de cada filtro.
  function handleFilterChange(event: React.ChangeEvent<HTMLSelectElement>) {
    setFilters({ ...filters, [event.target.name]: event.target.value });
  }

  // handleFilter aplica los filtros al enviar el formulario.
  function handleFilter(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    loadRentals(filters);
  }

  // handleSave registra un alquiler nuevo y actualiza las listas.
  async function handleSave(input: RentalInput) {
    setError("");
    setSuccess("");
    try {
      await createRental(input);
      setSuccess("Alquiler registrado correctamente");
      setFormKey(formKey + 1);
      loadRentals(filters);
      loadOptions(); // las copias disponibles cambiaron
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleView pide un alquiler por su id y muestra su detalle.
  async function handleView(rental: RentalDetail) {
    setError("");
    try {
      setDetail(await getRental(rental.id));
      window.scrollTo(0, 0);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleReturn marca un alquiler como devuelto después de pedir confirmación.
  async function handleReturn(rental: RentalDetail) {
    if (!window.confirm(`¿Registrar la devolución de "${rental.bookTitle}"?`)) {
      return;
    }
    setError("");
    setSuccess("");
    try {
      await returnRental(rental.id);
      setSuccess("Devolución registrada correctamente");
      setDetail(null);
      loadRentals(filters);
      loadOptions(); // las copias disponibles cambiaron
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  return (
    <>
      <h1 className="text-2xl font-bold">Alquileres</h1>

      <Message text={error} type="error" />
      <Message text={success} type="success" />

      {detail && (
        <section className="flex flex-col gap-2 rounded border border-gray-200 bg-white p-4 text-sm">
          <h2 className="text-lg font-semibold">Detalle del alquiler</h2>
          <p className="break-all">Código: {detail.id}</p>
          <p>Estado: {detail.status}</p>
          <p>Alquilado: {formatDate(detail.rentedAt)}</p>
          <p>Fecha límite: {formatDate(detail.dueDate)}</p>
          <p>Devuelto: {formatDate(detail.returnedAt)}</p>
          <div>
            <Button variant="secondary" onClick={() => setDetail(null)}>
              Cerrar
            </Button>
          </div>
        </section>
      )}

      <RentalForm key={formKey} books={books} clients={clients} onSave={handleSave} />

      <form
        onSubmit={handleFilter}
        className="flex flex-col gap-3 rounded border border-gray-200 bg-white p-4"
      >
        <h2 className="text-lg font-semibold">Lista de alquileres</h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Mostrar
            <select
              name="view"
              value={filters.view}
              onChange={handleFilterChange}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900"
            >
              <option value="all">Historial completo</option>
              <option value="active">Solo activos</option>
              <option value="overdue">Solo vencidos</option>
            </select>
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Libro
            <select
              name="bookId"
              value={filters.bookId}
              onChange={handleFilterChange}
              disabled={filters.view !== "all"}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900 disabled:bg-gray-100"
            >
              <option value="">Todos los libros</option>
              {books.map((book) => (
                <option key={book.id} value={book.id}>
                  {book.title}
                </option>
              ))}
            </select>
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
            Cliente
            <select
              name="clientId"
              value={filters.clientId}
              onChange={handleFilterChange}
              disabled={filters.view !== "all"}
              className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal text-gray-900 disabled:bg-gray-100"
            >
              <option value="">Todos los clientes</option>
              {clients.map((client) => (
                <option key={client.id} value={client.id}>
                  {client.firstName} {client.lastName}
                </option>
              ))}
            </select>
          </label>
        </div>
        <div>
          <Button type="submit">Filtrar</Button>
        </div>
      </form>

      {loading ? (
        <p className="text-sm text-gray-600">Cargando alquileres...</p>
      ) : (
        <RentalTable rentals={rentals} onView={handleView} onReturn={handleReturn} />
      )}
    </>
  );
}

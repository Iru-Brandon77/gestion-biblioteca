import { request, requestList } from "./api";

// Rental es un alquiler tal como lo devuelve el backend.
// returnedAt es null mientras el libro no se devuelve.
export type Rental = {
  id: string;
  bookId: string;
  clientId: string;
  rentedAt: string;
  dueDate: string;
  returnedAt: string | null;
  status: string;
};

// RentalDetail es un alquiler con el título del libro y el nombre del cliente.
export type RentalDetail = Rental & {
  bookTitle: string;
  clientName: string;
};

// RentalInput son los datos para registrar un alquiler. dueDate va como AAAA-MM-DD.
export type RentalInput = {
  bookId: string;
  clientId: string;
  dueDate: string;
};

// getRentals trae el historial; se puede filtrar por libro y por cliente. GET /api/rentals
export function getRentals(bookId: string, clientId: string) {
  const params = new URLSearchParams({ bookId: bookId, clientId: clientId });
  return requestList<RentalDetail>("/rentals?" + params.toString());
}

// getActiveRentals trae los alquileres sin devolver. GET /api/rentals/active
export function getActiveRentals() {
  return requestList<RentalDetail>("/rentals/active");
}

// getOverdueRentals trae los alquileres vencidos. GET /api/rentals/overdue
export function getOverdueRentals() {
  return requestList<RentalDetail>("/rentals/overdue");
}

// getRental trae un solo alquiler por su id. GET /api/rentals/:id
export function getRental(id: string) {
  return request<Rental>("/rentals/" + id);
}

// createRental registra un alquiler nuevo. POST /api/rentals
export function createRental(input: RentalInput) {
  return request<Rental>("/rentals", "POST", input);
}

// returnRental marca un alquiler como devuelto. POST /api/rentals/:id/return
export function returnRental(id: string) {
  return request<Rental>("/rentals/" + id + "/return", "POST");
}

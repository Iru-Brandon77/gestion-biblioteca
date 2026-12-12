import { request, requestList } from "./api";

// Client es un cliente tal como lo devuelve el backend.
export type Client = {
  id: string;
  firstName: string;
  lastName: string;
  idNumber: string;
  email: string;
  phone: string;
  registeredAt: string;
};

// ClientInput son los datos que se envían para crear o editar un cliente.
export type ClientInput = {
  firstName: string;
  lastName: string;
  idNumber: string;
  email: string;
  phone: string;
};

// getClients trae todos los clientes. GET /api/clients
export function getClients() {
  return requestList<Client>("/clients");
}

// getClient trae un solo cliente por su id. GET /api/clients/:id
export function getClient(id: string) {
  return request<Client>("/clients/" + id);
}

// createClient registra un cliente nuevo. POST /api/clients
export function createClient(input: ClientInput) {
  return request<Client>("/clients", "POST", input);
}

// updateClient guarda los cambios de un cliente. PUT /api/clients/:id
export function updateClient(id: string, input: ClientInput) {
  return request<Client>("/clients/" + id, "PUT", input);
}

// searchClients busca clientes por nombre, apellido o cédula. GET /api/clients/search
export function searchClients(q: string) {
  const params = new URLSearchParams({ q: q });
  return requestList<Client>("/clients/search?" + params.toString());
}

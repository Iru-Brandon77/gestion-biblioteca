import { request } from "./api";

// Health es la respuesta del backend cuando está funcionando.
export type Health = {
  message: string;
  status: string;
};

// getHealth revisa si el backend está encendido. GET /api/health
export function getHealth() {
  return request<Health>("/health");
}

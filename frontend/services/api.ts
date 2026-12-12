// Dirección base del backend. Se puede cambiar con la variable NEXT_PUBLIC_API_URL.
export const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api";

// request hace una petición al backend y devuelve el JSON de la respuesta.
// Si el backend responde con un error, lanza un Error con su mensaje.
export async function request<T>(
  path: string,
  method: string = "GET",
  body?: object,
): Promise<T> {
  let response: Response;
  try {
    response = await fetch(API_URL + path, {
      method: method,
      headers: { "Content-Type": "application/json" },
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new Error("No se pudo conectar con el servidor");
  }

  // 204 significa que todo salió bien pero no hay contenido (por ejemplo al eliminar).
  if (response.status === 204) {
    return null as T;
  }

  const data = await response.json();
  if (!response.ok) {
    throw new Error(data.error ?? "Ocurrió un error inesperado");
  }
  return data;
}

// requestList pide una lista con GET. Si el backend responde null, devuelve una lista vacía.
export async function requestList<T>(path: string): Promise<T[]> {
  const data = await request<T[] | null>(path);
  return data ?? [];
}

// getErrorMessage saca el texto de un error para mostrarlo en pantalla.
export function getErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }
  return "Ocurrió un error inesperado";
}

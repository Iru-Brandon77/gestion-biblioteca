// formatDate convierte una fecha del backend a día/mes/año. Si no hay fecha devuelve "-".
export function formatDate(value: string | null): string {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleDateString("es-EC");
}

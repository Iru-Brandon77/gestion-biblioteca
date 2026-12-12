import Button from "./Button";
import { RentalDetail } from "@/services/rentals";
import { formatDate } from "@/utils/format";

type RentalTableProps = {
  rentals: RentalDetail[];
  onView: (rental: RentalDetail) => void;
  onReturn: (rental: RentalDetail) => void;
};

// RentalTable muestra los alquileres en una tabla.
// El botón "Devolver" solo aparece si el alquiler sigue activo.
export default function RentalTable({ rentals, onView, onReturn }: RentalTableProps) {
  if (rentals.length === 0) {
    return <p className="text-sm text-gray-600">No hay alquileres para mostrar.</p>;
  }

  return (
    <div className="overflow-x-auto rounded border border-gray-200 bg-white">
      <table className="w-full text-left text-sm">
        <thead className="bg-gray-100 text-gray-700">
          <tr>
            <th className="px-3 py-2">Libro</th>
            <th className="px-3 py-2">Cliente</th>
            <th className="hidden px-3 py-2 md:table-cell">Alquilado</th>
            <th className="px-3 py-2">Fecha límite</th>
            <th className="hidden px-3 py-2 md:table-cell">Estado</th>
            <th className="px-3 py-2">Acciones</th>
          </tr>
        </thead>
        <tbody>
          {rentals.map((rental) => (
            <tr key={rental.id} className="border-t border-gray-200">
              <td className="px-3 py-2">{rental.bookTitle}</td>
              <td className="px-3 py-2">{rental.clientName}</td>
              <td className="hidden px-3 py-2 md:table-cell">
                {formatDate(rental.rentedAt)}
              </td>
              <td className="px-3 py-2">{formatDate(rental.dueDate)}</td>
              <td className="hidden px-3 py-2 md:table-cell">{rental.status}</td>
              <td className="px-3 py-2">
                <div className="flex flex-col gap-2 sm:flex-row">
                  <Button variant="secondary" onClick={() => onView(rental)}>
                    Ver
                  </Button>
                  {rental.status === "activo" && (
                    <Button onClick={() => onReturn(rental)}>Devolver</Button>
                  )}
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

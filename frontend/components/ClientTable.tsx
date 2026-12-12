import Button from "./Button";
import { Client } from "@/services/clients";
import { formatDate } from "@/utils/format";

type ClientTableProps = {
  clients: Client[];
  onEdit: (client: Client) => void;
};

// ClientTable muestra los clientes en una tabla.
// En celular se ocultan las columnas menos importantes y la tabla se puede deslizar.
export default function ClientTable({ clients, onEdit }: ClientTableProps) {
  if (clients.length === 0) {
    return <p className="text-sm text-gray-600">No hay clientes para mostrar.</p>;
  }

  return (
    <div className="overflow-x-auto rounded border border-gray-200 bg-white">
      <table className="w-full text-left text-sm">
        <thead className="bg-gray-100 text-gray-700">
          <tr>
            <th className="px-3 py-2">Apellidos</th>
            <th className="px-3 py-2">Nombres</th>
            <th className="px-3 py-2">Cédula</th>
            <th className="hidden px-3 py-2 md:table-cell">Correo</th>
            <th className="hidden px-3 py-2 md:table-cell">Celular</th>
            <th className="hidden px-3 py-2 lg:table-cell">Registro</th>
            <th className="px-3 py-2">Acciones</th>
          </tr>
        </thead>
        <tbody>
          {clients.map((client) => (
            <tr key={client.id} className="border-t border-gray-200">
              <td className="px-3 py-2">{client.lastName}</td>
              <td className="px-3 py-2">{client.firstName}</td>
              <td className="px-3 py-2">{client.idNumber}</td>
              <td className="hidden px-3 py-2 md:table-cell">{client.email}</td>
              <td className="hidden px-3 py-2 md:table-cell">{client.phone}</td>
              <td className="hidden px-3 py-2 lg:table-cell">
                {formatDate(client.registeredAt)}
              </td>
              <td className="px-3 py-2">
                <Button variant="secondary" onClick={() => onEdit(client)}>
                  Editar
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

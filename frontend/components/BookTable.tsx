import Button from "./Button";
import { Book } from "@/services/books";

type BookTableProps = {
  books: Book[];
  onEdit: (book: Book) => void;
  onDelete: (book: Book) => void;
};

// BookTable muestra los libros en una tabla.
// En celular se ocultan las columnas menos importantes y la tabla se puede deslizar.
export default function BookTable({ books, onEdit, onDelete }: BookTableProps) {
  if (books.length === 0) {
    return <p className="text-sm text-gray-600">No hay libros para mostrar.</p>;
  }

  return (
    <div className="overflow-x-auto rounded border border-gray-200 bg-white">
      <table className="w-full text-left text-sm">
        <thead className="bg-gray-100 text-gray-700">
          <tr>
            <th className="px-3 py-2">Título</th>
            <th className="hidden px-3 py-2 sm:table-cell">Autor</th>
            <th className="hidden px-3 py-2 md:table-cell">Año</th>
            <th className="hidden px-3 py-2 md:table-cell">Género</th>
            <th className="hidden px-3 py-2 lg:table-cell">ISBN</th>
            <th className="px-3 py-2">Disponibles</th>
            <th className="px-3 py-2">Acciones</th>
          </tr>
        </thead>
        <tbody>
          {books.map((book) => (
            <tr key={book.id} className="border-t border-gray-200">
              <td className="px-3 py-2">{book.title}</td>
              <td className="hidden px-3 py-2 sm:table-cell">{book.author}</td>
              <td className="hidden px-3 py-2 md:table-cell">{book.year}</td>
              <td className="hidden px-3 py-2 md:table-cell">{book.genre}</td>
              <td className="hidden px-3 py-2 lg:table-cell">{book.isbn}</td>
              <td className="px-3 py-2">
                {book.availableCopies} de {book.totalCopies}
              </td>
              <td className="px-3 py-2">
                <div className="flex flex-col gap-2 sm:flex-row">
                  <Button variant="secondary" onClick={() => onEdit(book)}>
                    Editar
                  </Button>
                  <Button variant="danger" onClick={() => onDelete(book)}>
                    Eliminar
                  </Button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

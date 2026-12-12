"use client";

import { useState } from "react";
import Button from "./Button";
import Field from "./Field";
import Message from "./Message";
import { getErrorMessage } from "@/services/api";
import { BookData, lookupByIsbn, lookupByTitle } from "@/services/openlibrary";

type OpenLibrarySearchProps = {
  onPick: (book: BookData) => void;
};

// OpenLibrarySearch busca un libro en Open Library por ISBN o por título
// y deja elegir un resultado para llenar el formulario de libros.
export default function OpenLibrarySearch({ onPick }: OpenLibrarySearchProps) {
  const [searchBy, setSearchBy] = useState("isbn");
  const [text, setText] = useState("");
  const [results, setResults] = useState<BookData[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // handleSearch consulta Open Library según la opción elegida (ISBN o título).
  async function handleSearch() {
    setLoading(true);
    setError("");
    setResults([]);
    try {
      if (searchBy === "isbn") {
        setResults(await lookupByIsbn(text));
      } else {
        setResults(await lookupByTitle(text));
      }
    } catch (err) {
      setError(getErrorMessage(err));
    }
    setLoading(false);
  }

  return (
    <div className="flex flex-col gap-3 rounded border border-gray-200 bg-gray-50 p-3">
      <p className="text-sm font-medium text-gray-700">
        Autocompletar con Open Library (opcional)
      </p>
      <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
        <label className="flex flex-col gap-1 text-sm font-medium text-gray-700">
          Buscar por
          <select
            value={searchBy}
            onChange={(event) => setSearchBy(event.target.value)}
            className="rounded border border-gray-300 bg-white px-3 py-2 text-base font-normal"
          >
            <option value="isbn">ISBN</option>
            <option value="title">Título</option>
          </select>
        </label>
        <div className="sm:flex-1">
          <Field
            label="Texto a buscar"
            name="openLibraryText"
            value={text}
            onChange={(event) => setText(event.target.value)}
          />
        </div>
        <Button variant="secondary" onClick={handleSearch} disabled={loading}>
          {loading ? "Buscando..." : "Buscar"}
        </Button>
      </div>

      <Message text={error} type="error" />

      {results.length > 0 && (
        <ul className="flex flex-col gap-2">
          {results.map((book, index) => (
            <li
              key={index}
              className="flex flex-col gap-2 rounded border border-gray-200 bg-white p-2 text-sm sm:flex-row sm:items-center sm:justify-between"
            >
              <span>
                <strong>{book.title}</strong> — {book.author} ({book.year})
              </span>
              <Button variant="secondary" onClick={() => onPick(book)}>
                Usar estos datos
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

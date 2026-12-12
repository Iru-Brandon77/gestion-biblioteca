"use client";

import { useEffect, useState } from "react";
import Message from "@/components/Message";
import { getErrorMessage } from "@/services/api";
import { getSummary, Summary } from "@/services/books";
import { getHealth } from "@/services/health";

// Home es la página de inicio: muestra el resumen del inventario.
export default function Home() {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // loadData comprueba que el backend responde y pide el resumen del inventario.
  async function loadData() {
    setLoading(true);
    try {
      await getHealth(); // si el backend no responde, se muestra el error
      setSummary(await getSummary());
    } catch (err) {
      setError(getErrorMessage(err));
    }
    setLoading(false);
  }

  // Al abrir la página se cargan los datos una sola vez.
  useEffect(() => {
    loadData();
  }, []);

  return (
    <>
      <h1 className="text-2xl font-bold">Inicio</h1>

      {loading && <p className="text-sm text-gray-600">Cargando...</p>}
      <Message text={error} type="error" />

      {summary && (
        <section className="grid grid-cols-2 gap-3 md:grid-cols-3">
          <SummaryCard label="Libros" value={summary.totalBooks} />
          <SummaryCard label="Copias en total" value={summary.totalCopies} />
          <SummaryCard label="Copias disponibles" value={summary.availableCopies} />
          <SummaryCard label="Copias alquiladas" value={summary.rentedCopies} />
          <SummaryCard label="Alquileres activos" value={summary.activeRentals} />
          <SummaryCard label="Alquileres vencidos" value={summary.overdueRentals} />
        </section>
      )}
    </>
  );
}

// SummaryCard muestra un número del resumen con su nombre.
function SummaryCard({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded border border-gray-200 bg-white p-4">
      <p className="text-sm text-gray-600">{label}</p>
      <p className="text-3xl font-bold">{value}</p>
    </div>
  );
}

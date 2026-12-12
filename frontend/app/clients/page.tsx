"use client";

import { useEffect, useState } from "react";
import Button from "@/components/Button";
import ClientForm from "@/components/ClientForm";
import ClientTable from "@/components/ClientTable";
import Field from "@/components/Field";
import Message from "@/components/Message";
import { getErrorMessage } from "@/services/api";
import {
  Client,
  ClientInput,
  createClient,
  getClient,
  searchClients,
  updateClient,
} from "@/services/clients";

// ClientsPage es la pantalla de clientes: buscar, crear y editar.
export default function ClientsPage() {
  const [clients, setClients] = useState<Client[]>([]);
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<Client | null>(null);
  const [formKey, setFormKey] = useState(0); // al cambiarlo, el formulario se reinicia
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  // loadClients pide al backend los clientes que coinciden con el texto.
  // Con el texto vacío trae todos.
  async function loadClients(text: string) {
    setLoading(true);
    try {
      setClients(await searchClients(text));
    } catch (err) {
      setError(getErrorMessage(err));
    }
    setLoading(false);
  }

  // Al abrir la página se cargan todos los clientes una sola vez.
  useEffect(() => {
    loadClients("");
  }, []);

  // handleSearch busca clientes al enviar el formulario de búsqueda.
  function handleSearch(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    loadClients(query);
  }

  // handleClear borra la búsqueda y vuelve a mostrar todos los clientes.
  function handleClear() {
    setQuery("");
    setError("");
    setSuccess("");
    loadClients("");
  }

  // handleSave crea un cliente nuevo o guarda los cambios del que se está editando.
  async function handleSave(input: ClientInput) {
    setError("");
    setSuccess("");
    try {
      if (editing) {
        await updateClient(editing.id, input);
        setSuccess("Cliente actualizado correctamente");
      } else {
        await createClient(input);
        setSuccess("Cliente registrado correctamente");
      }
      setEditing(null);
      setFormKey(formKey + 1);
      loadClients(query);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleEdit pide el cliente al backend y lo pone en el formulario.
  async function handleEdit(client: Client) {
    setError("");
    setSuccess("");
    try {
      setEditing(await getClient(client.id));
      setFormKey(formKey + 1);
      window.scrollTo(0, 0);
    } catch (err) {
      setError(getErrorMessage(err));
    }
  }

  // handleCancel sale del modo edición y limpia el formulario.
  function handleCancel() {
    setEditing(null);
    setFormKey(formKey + 1);
  }

  return (
    <>
      <h1 className="text-2xl font-bold">Clientes</h1>

      <Message text={error} type="error" />
      <Message text={success} type="success" />

      <ClientForm key={formKey} client={editing} onSave={handleSave} onCancel={handleCancel} />

      <form
        onSubmit={handleSearch}
        className="flex flex-col gap-3 rounded border border-gray-200 bg-white p-4 sm:flex-row sm:items-end"
      >
        <div className="sm:flex-1">
          <Field
            label="Buscar por nombre, apellido o cédula"
            name="q"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
        </div>
        <div className="flex flex-wrap gap-2">
          <Button type="submit">Buscar</Button>
          <Button variant="secondary" onClick={handleClear}>
            Limpiar
          </Button>
        </div>
      </form>

      {loading ? (
        <p className="text-sm text-gray-600">Cargando clientes...</p>
      ) : (
        <ClientTable clients={clients} onEdit={handleEdit} />
      )}
    </>
  );
}

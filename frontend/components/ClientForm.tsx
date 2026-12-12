"use client";

import { useState } from "react";
import Button from "./Button";
import Field from "./Field";
import { Client, ClientInput } from "@/services/clients";

type ClientFormProps = {
  client: Client | null; // cliente que se está editando, o null si es uno nuevo
  onSave: (input: ClientInput) => void;
  onCancel: () => void;
};

// ClientForm es el formulario para crear o editar un cliente.
export default function ClientForm({ client, onSave, onCancel }: ClientFormProps) {
  const [form, setForm] = useState<ClientInput>({
    firstName: client ? client.firstName : "",
    lastName: client ? client.lastName : "",
    idNumber: client ? client.idNumber : "",
    email: client ? client.email : "",
    phone: client ? client.phone : "",
  });

  // handleChange guarda en el estado lo que se escribe en cada campo.
  function handleChange(event: React.ChangeEvent<HTMLInputElement>) {
    setForm({ ...form, [event.target.name]: event.target.value });
  }

  // handleSubmit entrega los datos del formulario a la página.
  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSave(form);
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-col gap-4 rounded border border-gray-200 bg-white p-4"
    >
      <h2 className="text-lg font-semibold">
        {client ? "Editar cliente" : "Nuevo cliente"}
      </h2>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field label="Nombres" name="firstName" value={form.firstName} onChange={handleChange} required />
        <Field label="Apellidos" name="lastName" value={form.lastName} onChange={handleChange} required />
        <Field label="Cédula" name="idNumber" value={form.idNumber} onChange={handleChange} required />
        <Field label="Correo" name="email" type="email" value={form.email} onChange={handleChange} required />
        <Field label="Celular" name="phone" type="tel" value={form.phone} onChange={handleChange} required placeholder="09XXXXXXXX" />
      </div>

      <div className="flex flex-wrap gap-2">
        <Button type="submit">{client ? "Guardar cambios" : "Registrar cliente"}</Button>
        {client && (
          <Button variant="secondary" onClick={onCancel}>
            Cancelar
          </Button>
        )}
      </div>
    </form>
  );
}

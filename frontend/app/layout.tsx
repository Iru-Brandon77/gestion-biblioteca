import type { Metadata } from "next";
import "./globals.css";
import Navbar from "@/components/Navbar";

export const metadata: Metadata = {
  title: "Gestión de biblioteca",
  description: "Sistema de gestión de inventario y alquiler de libros",
};

// RootLayout es la estructura común de todas las páginas: el menú arriba y el contenido debajo.
export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="es" className="h-full antialiased">
      <body className="flex min-h-full flex-col bg-gray-50 font-sans text-gray-900">
        <Navbar />
        <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 px-4 py-6">
          {children}
        </main>
      </body>
    </html>
  );
}

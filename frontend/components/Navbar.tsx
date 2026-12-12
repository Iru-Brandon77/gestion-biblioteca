import Link from "next/link";

// Páginas del sistema que aparecen en el menú.
const links = [
  { href: "/", label: "Inicio" },
  { href: "/books", label: "Libros" },
  { href: "/clients", label: "Clientes" },
  { href: "/rentals", label: "Alquileres" },
];

// Navbar es el menú superior. En celular los enlaces bajan a otra línea.
export default function Navbar() {
  return (
    <header className="bg-blue-700 text-white">
      <nav className="mx-auto flex max-w-5xl flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
        <span className="text-lg font-bold">Gestión de biblioteca</span>
        <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
          {links.map((link) => (
            <li key={link.href}>
              <Link href={link.href} className="hover:underline">
                {link.label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </header>
  );
}

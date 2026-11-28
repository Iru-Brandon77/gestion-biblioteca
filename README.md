# Gestión de biblioteca

Sistema web de gestión de inventario para una biblioteca que alquila libros físicos. Permite saber qué libros están en stock, qué libros están alquilados y quién los alquiló.

## Estructura

```
gestion-biblioteca/
├── backend/          ← Go 
├── frontend/         ← Next.js 
├── docs/            
├── .gitignore
└── README.md
```

## Requisitos

- Go 1.27 o superior
- Node.js 20 o superior

## Cómo ejecutar

Backend:

```bash
cd backend
go run ./cmd/api
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

La interfaz se abre en http://localhost:3000.

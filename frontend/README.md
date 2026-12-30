# Universal Dumper — Frontend

Dark reverse engineering workspace (Next.js App Router + TypeScript + Tailwind CSS +
Framer Motion + Lucide + React Query + Monaco Editor + Recharts).

## Menjalankan

```bash
npm install
cp .env.example .env.local   # sesuaikan NEXT_PUBLIC_API_BASE_URL bila perlu
npm run dev                  # http://localhost:3000
```

Backend Go diharapkan berjalan di `http://localhost:8080` (default
`NEXT_PUBLIC_API_BASE_URL`). Tanpa backend, halaman menampilkan error state
dengan tombol retry — tidak ada mock API atau data dummy.

## Build

```bash
npm run build
npm run start
```

## Struktur

- `app/` — route: Overview (`/`), `analysis/new`, `analysis/[id]`, `unity`,
  `non-unity`, `protection`, `history`, `settings`
- `components/` — `layout` (sidebar/shell), `dashboard`, `upload`, `analysis`,
  `results`, `ui` (primitif)
- `services/api.ts` — client API sesuai kontrak backend (upload XHR progress,
  SSE progress, export blob)
- `hooks/` — debounce, preferensi localStorage, SSE job progress
- `types/` — tipe domain & konstanta analisis
- `lib/` — util format dan preferensi

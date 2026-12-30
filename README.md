# Universal Dumper Web

Platform analisis binary Android & Unity: frontend Next.js + backend Golang.
Analisis statis dan diagnostik saja pada file yang pengguna berhak analisis.
Tidak ada mekanisme melewati anti-cheat, DRM, autentikasi, atau kontrol keamanan pihak ketiga.
Binary yang di-upload tidak pernah dijalankan di server.

## Menjalankan

Backend (port 8080):

```bash
cd backend
go run ./cmd/server
```

Env backend: `PORT` (8080), `MAX_UPLOAD_MB` (200), `WORKERS`, `JOB_TIMEOUT_SEC`,
`UPLOAD_DIR`, `RESULT_DIR`, `CORS_ORIGIN`. Lihat `backend/.env.example`.

Frontend (port 3000):

```bash
cd frontend
npm install
npm run dev
```

Env frontend: `NEXT_PUBLIC_API_BASE_URL` (default `http://localhost:8080`).
Lihat `frontend/.env.example`. Build production: `npm run build && npm run start`.

## Struktur

- `frontend/` — Next.js App Router, TypeScript, Tailwind, Framer Motion, Lucide,
  React Query, Monaco Editor, Recharts.
- `backend/` — Go stdlib saja: `cmd/server`, `internal/api/{handlers,middleware}`,
  `internal/engine/{il2cpp,mono,elf,symbols}`,
  `internal/analyzer/{binary,metadata,protection}`,
  `internal/{extractor,exporter,storage,models}`.

## API

`POST /api/v1/upload`, `POST /api/v1/analyze`, `GET /api/v1/analyze/:id`,
`GET /api/v1/analyze/:id/progress` (SSE), `POST /api/v1/analyze/:id/cancel`,
`GET /api/v1/analyze/:id/classes|methods|fields|offsets|protection|raw`,
`GET /api/v1/analyze/:id/export?format=txt|json|csv|hpp&scope=complete|classes|methods|fields|offsets`,
`GET /api/v1/history`, `GET /api/v1/stats`, `DELETE /api/v1/analyze/:id`.

## Keterbatasan jujur

- Tabel type/method/field IL2CPP yang bergantung versi metadata tidak didekode;
  class/method IL2CPP berasal dari simbol `libil2cpp.so`, string metadata diekstrak nyata.
- Tabel ECMA-335 `#~` Mono tidak didekode; class/method Mono adalah inferensi
  berpola dari string dan ditandai `inferred`.
- Package name APK adalah heuristik string pool AndroidManifest biner.
- Demangle C++ hanya nama terkualifikasi; string dibatasi 10.000 per job.

# Universal Dumper — Backend (Go)

Static analysis service for ELF/SO, PE DLL/EXE, DEX, APK, Unity IL2CPP
(`global-metadata.dat` + `libil2cpp.so`) and Unity Mono/.NET assemblies.
Standard library only — builds offline. Uploaded binaries are **never
executed**; analysis is purely static and protection analysis is
detection-only (no anti-cheat/DRM/auth bypass).

## Run

```sh
export PATH=$HOME/workspace/tools/go/bin:$PATH
cd backend
go run ./cmd/server          # listens on :8080
# or: go build -o server ./cmd/server && ./server
```

Configuration via environment (see `.env.example`): `PORT` (8080),
`UPLOAD_DIR` (uploads), `RESULT_DIR` (results), `MAX_UPLOAD_MB` (200,
per file), `WORKERS` (4), `JOB_TIMEOUT_SEC` (300), `CORS_ORIGIN`
(extra origins; `http://localhost:3000` and `http://127.0.0.1:3000`
are always allowed).

Jobs persist as `results/<id>.json` and are reloaded on startup;
uploads live in `uploads/<jobid>/`.

## API

| Method | Path | Notes |
|---|---|---|
| POST | `/api/v1/upload` | multipart `files` (multi) + `analysisType` (`auto\|il2cpp\|mono\|non-unity\|protection`) → `{jobs:[JobSummary]}` |
| POST | `/api/v1/analyze` | `{id, analysisType}` re-run an existing job |
| GET | `/api/v1/analyze/:id` | JobDetail with summary + counts |
| GET | `/api/v1/analyze/:id/progress` | SSE `data: {progress,stage,status}` |
| POST | `/api/v1/analyze/:id/cancel` | cancel queued/running job |
| GET | `/api/v1/analyze/:id/classes\|methods\|fields\|offsets` | `?search=&page=&pageSize=&sort=name\|-name` → `{items,total,page,pageSize}` |
| GET | `/api/v1/analyze/:id/protection` | `{items:[{type,status,evidence,confidence,recommendation}]}` |
| GET | `/api/v1/analyze/:id/raw` | `{content}` C++/HPP-style dump |
| GET | `/api/v1/analyze/:id/export?format=txt\|json\|csv\|hpp&scope=complete\|classes\|methods\|fields\|offsets` | file download |
| GET | `/api/v1/history` | `{items:[JobSummary]}` |
| GET | `/api/v1/stats` | totals, 14-day activity, recent |
| DELETE | `/api/v1/analyze/:id` | delete job + files |
| GET | `/health` | liveness |

Addresses/offsets/RVAs are hex strings (`"0x1DC"`). `inferred: true`
marks entries derived from naming patterns rather than explicit
metadata. `confidence` is 0..1.

## Honest limitations

- **IL2CPP metadata**: header, version, identifier-string heap and
  string literals are parsed; the version-dependent type/method/field
  tables are **not** decoded, so classes/methods come from
  `libil2cpp.so` symbols. This is stated in `detectionReport`.
- **Mono/.NET**: `#Strings`/`#US` heaps are extracted; class/method
  entries are pattern-based inference (dotted PascalCase, `get_/set_`)
  marked `inferred`. ECMA-335 `#~` tables are not decoded.
- **APK package name** is a heuristic guess from the binary manifest
  string pool.
- ELF demangling is partial (qualified name only, no argument types).

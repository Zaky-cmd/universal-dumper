import type { ClassItem, ExportFormat, ExportScope, FieldItem, JobDetail, JobSummary, MethodItem, OffsetItem, Paged, ProtectionItem, Stats } from "@/types";

export const API_BASE_URL = (process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080").replace(/\/$/, "");

export class ApiError extends Error {
  status: number;
  constructor(message: string, status = 0) { super(message); this.status = status; }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, { ...init, headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) } });
  } catch {
    throw new ApiError(`Tidak dapat terhubung ke backend di ${API_BASE_URL}. Pastikan server Go berjalan.`);
  }
  if (!res.ok) {
    let msg = `Request gagal (${res.status})`;
    try { const body = await res.json(); msg = body?.error ?? body?.message ?? msg; } catch { /* bukan JSON */ }
    throw new ApiError(msg, res.status);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const qs = (params: Record<string, string | number | undefined>) => {
  const p = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => { if (v !== undefined && v !== "") p.set(k, String(v)); });
  const s = p.toString();
  return s ? `?${s}` : "";
};

export interface UploadHandle { promise: Promise<{ jobs: JobSummary[] }>; abort: () => void }

/** Upload multipart dengan progress via XMLHttpRequest. */
export function uploadFiles(files: File[], analysisType: string, onProgress: (pct: number) => void): UploadHandle {
  const xhr = new XMLHttpRequest();
  const promise = new Promise<{ jobs: JobSummary[] }>((resolve, reject) => {
    const form = new FormData();
    files.forEach((f) => form.append("files", f));
    form.append("analysisType", analysisType);
    xhr.open("POST", `${API_BASE_URL}/api/v1/upload`);
    xhr.upload.onprogress = (e) => { if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100)); };
    xhr.onload = () => {
      try {
        const body = JSON.parse(xhr.responseText);
        if (xhr.status >= 200 && xhr.status < 300) resolve(body);
        else reject(new ApiError(body?.error ?? body?.message ?? `Upload gagal (${xhr.status})`, xhr.status));
      } catch { reject(new ApiError(`Respons upload tidak valid (${xhr.status})`, xhr.status)); }
    };
    xhr.onerror = () => reject(new ApiError(`Tidak dapat terhubung ke backend di ${API_BASE_URL}.`));
    xhr.onabort = () => reject(new ApiError("Upload dibatalkan."));
    xhr.send(form);
  });
  return { promise, abort: () => xhr.abort() };
}

export const api = {
  stats: () => request<Stats>("/api/v1/stats"),
  history: () => request<{ items: JobSummary[] }>("/api/v1/history"),
  analyze: (id: string, analysisType: string) =>
    request<JobDetail | JobSummary>("/api/v1/analyze", { method: "POST", body: JSON.stringify({ id, analysisType }) }),
  cancel: (id: string) => request<unknown>(`/api/v1/analyze/${encodeURIComponent(id)}/cancel`, { method: "POST" }),
  job: (id: string) => request<JobDetail>(`/api/v1/analyze/${encodeURIComponent(id)}`),
  remove: (id: string) => request<void>(`/api/v1/analyze/${encodeURIComponent(id)}`, { method: "DELETE" }),
  classes: (id: string, search: string, page: number, pageSize: number) =>
    request<Paged<ClassItem>>(`/api/v1/analyze/${encodeURIComponent(id)}/classes${qs({ search, page, pageSize })}`),
  methods: (id: string, search: string, page: number, pageSize: number) =>
    request<Paged<MethodItem>>(`/api/v1/analyze/${encodeURIComponent(id)}/methods${qs({ search, page, pageSize })}`),
  fields: (id: string, search: string, page: number, pageSize: number) =>
    request<Paged<FieldItem>>(`/api/v1/analyze/${encodeURIComponent(id)}/fields${qs({ search, page, pageSize })}`),
  offsets: (id: string, search: string, page: number, pageSize: number) =>
    request<Paged<OffsetItem>>(`/api/v1/analyze/${encodeURIComponent(id)}/offsets${qs({ search, page, pageSize })}`),
  protection: (id: string) => request<{ items: ProtectionItem[] }>(`/api/v1/analyze/${encodeURIComponent(id)}/protection`),
  raw: (id: string) => request<{ content: string }>(`/api/v1/analyze/${encodeURIComponent(id)}/raw`),
  progressUrl: (id: string) => `${API_BASE_URL}/api/v1/analyze/${encodeURIComponent(id)}/progress`,
  exportUrl: (id: string, format: ExportFormat, scope: ExportScope) =>
    `${API_BASE_URL}/api/v1/analyze/${encodeURIComponent(id)}/export${qs({ format, scope })}`,
  async exportBlob(id: string, format: ExportFormat, scope: ExportScope): Promise<Blob> {
    let res: Response;
    try { res = await fetch(api.exportUrl(id, format, scope)); }
    catch { throw new ApiError(`Tidak dapat terhubung ke backend di ${API_BASE_URL}.`); }
    if (!res.ok) throw new ApiError(`Export gagal (${res.status})`, res.status);
    return res.blob();
  },
};

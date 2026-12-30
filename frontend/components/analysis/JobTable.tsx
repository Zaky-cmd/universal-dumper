"use client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ExternalLink, Search, Trash2 } from "lucide-react";
import Link from "next/link";
import { useMemo, useState } from "react";
import { Button, Card, EmptyState, Input, ProgressBar, Select, Skeleton, StatusBadge } from "@/components/ui";
import { formatBytes, formatDate, formatDuration, formatNumber } from "@/lib/utils";
import { api } from "@/services/api";
import type { JobSummary } from "@/types";

export function JobTableSkeleton() {
  return <Card className="space-y-3 p-4">{Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="h-12" />)}</Card>;
}

export default function JobTable({ jobs, searchable = true }: { jobs: JobSummary[]; searchable?: boolean }) {
  const queryClient = useQueryClient();
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("all");
  const [confirmId, setConfirmId] = useState<string | null>(null);

  const remove = useMutation({
    mutationFn: (id: string) => api.remove(id),
    onSuccess: () => {
      setConfirmId(null);
      queryClient.invalidateQueries({ queryKey: ["history"] });
      queryClient.invalidateQueries({ queryKey: ["stats"] });
    },
  });

  const filtered = useMemo(() => jobs.filter((j) => {
    const q = search.trim().toLowerCase();
    const matchQ = !q || j.fileName.toLowerCase().includes(q) || (j.engine ?? "").toLowerCase().includes(q) || (j.analysisType ?? "").toLowerCase().includes(q);
    const matchS = status === "all" || j.status === status;
    return matchQ && matchS;
  }), [jobs, search, status]);

  const statuses = useMemo(() => Array.from(new Set(jobs.map((j) => j.status).filter(Boolean))), [jobs]);

  return (
    <Card className="overflow-hidden">
      {searchable && (
        <div className="flex flex-col gap-3 border-b border-line p-4 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-faint" />
            <Input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Cari nama file, engine, atau tipe…" className="pl-10" aria-label="Cari riwayat" />
          </div>
          <Select value={status} onChange={(e) => setStatus(e.target.value)} aria-label="Filter status">
            <option value="all">Semua status</option>
            {statuses.map((s) => <option key={s} value={s}>{s}</option>)}
          </Select>
        </div>
      )}
      {remove.isError && <p role="alert" className="border-b border-line bg-red-500/[0.06] px-4 py-2.5 text-sm text-red-200">{remove.error instanceof Error ? remove.error.message : "Gagal menghapus."}</p>}
      {filtered.length === 0 ? (
        <EmptyState title={jobs.length === 0 ? "Belum ada riwayat dump" : "Tidak ada hasil yang cocok"}
          desc={jobs.length === 0 ? "Analisis yang kamu jalankan akan muncul di sini." : "Coba ubah kata kunci atau filter status."}
          action={jobs.length === 0 ? <Link href="/analysis/new" className="mt-2 inline-flex min-h-[40px] items-center rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-4 py-2 text-sm font-medium text-white">New Analysis</Link> : undefined} />
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full min-w-[820px] text-left text-sm">
            <thead>
              <tr className="border-b border-line text-xs uppercase tracking-wide text-faint">
                <th className="px-4 py-3 font-medium">File</th>
                <th className="px-4 py-3 font-medium">Engine / Tipe</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">Classes / Methods</th>
                <th className="px-4 py-3 font-medium">Tanggal</th>
                <th className="px-4 py-3 font-medium">Durasi</th>
                <th className="px-4 py-3 text-right font-medium">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {filtered.map((j) => (
                <tr key={j.id} className="transition hover:bg-white/[0.02]">
                  <td className="max-w-[260px] px-4 py-3">
                    <Link href={`/analysis/${j.id}`} className="block truncate font-medium text-slate-100 hover:text-violet-300">{j.fileName}</Link>
                    <span className="text-xs text-faint">{formatBytes(j.fileSize)}</span>
                    {(j.status === "running" || j.status === "queued") && <ProgressBar value={j.progress ?? 0} className="mt-2 h-1.5" />}
                  </td>
                  <td className="px-4 py-3 text-muted">{j.engine || "—"}<span className="block text-xs text-faint">{j.analysisType}</span></td>
                  <td className="px-4 py-3"><StatusBadge status={j.status} /></td>
                  <td className="px-4 py-3 tabular-nums text-muted">{formatNumber(j.classCount)} / {formatNumber(j.methodCount)}</td>
                  <td className="whitespace-nowrap px-4 py-3 text-muted">{formatDate(j.createdAt)}</td>
                  <td className="whitespace-nowrap px-4 py-3 text-muted">{formatDuration(j.durationMs)}</td>
                  <td className="px-4 py-3">
                    <div className="flex items-center justify-end gap-1">
                      <Link href={`/analysis/${j.id}`} aria-label={`Buka hasil ${j.fileName}`} className="rounded-lg p-2 text-muted transition hover:bg-white/5 hover:text-white"><ExternalLink size={16} /></Link>
                      {confirmId === j.id ? (
                        <>
                          <Button variant="danger" disabled={remove.isPending} onClick={() => remove.mutate(j.id)} className="min-h-[34px] px-2.5 text-xs">{remove.isPending ? "Menghapus…" : "Yakin hapus"}</Button>
                          <Button variant="ghost" onClick={() => setConfirmId(null)} className="min-h-[34px] px-2.5 text-xs">Batal</Button>
                        </>
                      ) : (
                        <button onClick={() => setConfirmId(j.id)} aria-label={`Hapus ${j.fileName}`} className="rounded-lg p-2 text-muted transition hover:bg-red-500/10 hover:text-red-300"><Trash2 size={16} /></button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Card>
  );
}

"use client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, Ban, FileArchive } from "lucide-react";
import Link from "next/link";
import { useEffect } from "react";
import { Button, Card, ProgressBar, StatusBadge } from "@/components/ui";
import { useJobProgress } from "@/hooks";
import { formatBytes } from "@/lib/utils";
import { api } from "@/services/api";
import type { JobSummary } from "@/types";

export default function JobProgressCard({ job }: { job: JobSummary }) {
  const queryClient = useQueryClient();
  const terminal = ["completed", "failed", "cancelled"].includes(job.status);
  const { event, error } = useJobProgress(job.id, !terminal);
  const status = event?.status ?? job.status;
  const progress = event?.progress ?? job.progress ?? 0;
  const stage = event?.stage ?? "";
  const isTerminal = ["completed", "failed", "cancelled"].includes(status);

  useEffect(() => {
    if (isTerminal) {
      queryClient.invalidateQueries({ queryKey: ["stats"] });
      queryClient.invalidateQueries({ queryKey: ["history"] });
    }
  }, [isTerminal, queryClient]);

  const cancel = useMutation({
    mutationFn: () => api.cancel(job.id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["history"] }),
  });

  return (
    <Card className="p-4 sm:p-5">
      <div className="flex flex-wrap items-center gap-3">
        <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-line bg-white/[0.04] text-violet-300"><FileArchive size={20} /></span>
        <div className="min-w-0 flex-1">
          <p className="truncate font-medium text-white">{job.fileName}</p>
          <p className="text-xs text-faint">{formatBytes(job.fileSize)} · {job.analysisType}{stage ? ` · ${stage}` : ""}</p>
        </div>
        <StatusBadge status={status} />
      </div>
      <div className="mt-4 space-y-2">
        <div className="flex items-center justify-between text-xs text-muted">
          <span aria-live="polite">{isTerminal ? (status === "completed" ? "Analisis selesai" : `Analisis ${status}`) : stage || "Menganalisis…"}</span>
          <span className="font-mono tabular-nums text-slate-200">{Math.round(progress)}%</span>
        </div>
        <ProgressBar value={progress} />
        {error && !isTerminal && <p className="text-xs text-amber-300">{error}</p>}
        {cancel.isError && <p className="text-xs text-red-300">{cancel.error instanceof Error ? cancel.error.message : "Gagal membatalkan."}</p>}
      </div>
      <div className="mt-4 flex flex-wrap gap-2">
        {!isTerminal && (
          <Button variant="danger" disabled={cancel.isPending} onClick={() => cancel.mutate()}>
            <Ban size={15} /> {cancel.isPending ? "Membatalkan…" : "Cancel Analysis"}
          </Button>
        )}
        <Link href={`/analysis/${job.id}`}
          className="inline-flex min-h-[40px] items-center gap-2 rounded-xl border border-line px-4 py-2 text-sm font-medium text-slate-200 transition hover:border-violet-500/40 hover:bg-white/5">
          Buka Workspace <ArrowRight size={15} />
        </Link>
      </div>
    </Card>
  );
}

"use client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { motion } from "framer-motion";
import { AlertTriangle, ArrowLeft, Ban, Boxes, FileCode2, FunctionSquare, LayoutGrid, MapPin, RefreshCw, ShieldCheck, TerminalSquare } from "lucide-react";
import Link from "next/link";
import { use, useEffect, useState } from "react";
import DataTableTab from "@/components/results/DataTableTab";
import ExportMenu from "@/components/results/ExportMenu";
import ProtectionTab from "@/components/results/ProtectionTab";
import RawTab from "@/components/results/RawTab";
import SummaryTab from "@/components/results/SummaryTab";
import { Button, Card, ErrorState, ProgressBar, Skeleton, StatusBadge } from "@/components/ui";
import { useJobProgress } from "@/hooks";
import { cn, formatBytes } from "@/lib/utils";
import { api } from "@/services/api";
import type { ClassItem, ExportScope, FieldItem, MethodItem, OffsetItem, ResultTab } from "@/types";

const TABS: { value: ResultTab; label: string; icon: typeof LayoutGrid }[] = [
  { value: "summary", label: "Summary", icon: LayoutGrid },
  { value: "classes", label: "Classes", icon: Boxes },
  { value: "methods", label: "Methods", icon: FunctionSquare },
  { value: "fields", label: "Fields", icon: FileCode2 },
  { value: "offsets", label: "Offsets", icon: MapPin },
  { value: "protection", label: "Protection", icon: ShieldCheck },
  { value: "raw", label: "Raw Output", icon: TerminalSquare },
];

const TAB_SCOPE: Partial<Record<ResultTab, ExportScope>> = {
  summary: "complete", classes: "classes", methods: "methods", fields: "fields", offsets: "offsets", protection: "complete", raw: "complete",
};

export default function AnalysisResultPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const [tab, setTab] = useState<ResultTab>("summary");
  const queryClient = useQueryClient();

  const job = useQuery({ queryKey: ["job", id], queryFn: () => api.job(id) });
  const status = job.data?.status ?? "";
  const running = status === "running" || status === "queued" || status === "uploading";
  const { event } = useJobProgress(id, running);

  useEffect(() => {
    if (event && ["completed", "failed", "cancelled"].includes(event.status)) {
      queryClient.invalidateQueries({ queryKey: ["job", id] });
      queryClient.invalidateQueries({ queryKey: ["history"] });
      queryClient.invalidateQueries({ queryKey: ["stats"] });
    }
  }, [event, id, queryClient]);

  const cancel = useMutation({
    mutationFn: () => api.cancel(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["job", id] }),
  });

  if (job.isLoading) {
    return <div className="space-y-4"><Skeleton className="h-8 w-72" /><Skeleton className="h-24" /><Skeleton className="h-[420px]" /></div>;
  }
  if (job.isError || !job.data) {
    return <Card><ErrorState message={job.error instanceof Error ? job.error.message : "Job tidak ditemukan."} onRetry={() => job.refetch()} /></Card>;
  }

  const data = job.data;
  const progress = event?.progress ?? data.progress ?? 0;
  const stage = event?.stage ?? data.stage ?? "";

  return (
    <div>
      <Link href="/history" className="mb-4 inline-flex items-center gap-1.5 text-sm text-muted transition hover:text-white">
        <ArrowLeft size={15} /> Kembali ke Dump History
      </Link>
      <div className="mb-5 flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0">
          <h1 className="break-all text-2xl font-bold tracking-tight text-white sm:text-3xl">{data.fileName}</h1>
          <p className="mt-1 text-sm text-muted">
            {formatBytes(data.fileSize)} · {data.analysisType}
            {data.summary?.engine ? ` · ${data.summary.engine}` : ""}
            {data.summary?.architecture ? ` · ${data.summary.architecture}` : ""}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <StatusBadge status={event?.status ?? data.status} />
          <Button variant="outline" onClick={() => job.refetch()} disabled={job.isFetching} aria-label="Muat ulang">
            <RefreshCw size={15} className={job.isFetching ? "animate-spin" : ""} /> Refresh
          </Button>
          {running && (
            <Button variant="danger" disabled={cancel.isPending} onClick={() => cancel.mutate()}>
              <Ban size={15} /> {cancel.isPending ? "Membatalkan…" : "Cancel"}
            </Button>
          )}
        </div>
      </div>

      {running && (
        <Card className="mb-5 p-4 sm:p-5">
          <div className="mb-2 flex items-center justify-between text-sm">
            <span className="text-muted" aria-live="polite">{stage || "Menganalisis…"}</span>
            <span className="font-mono font-semibold tabular-nums text-white">{Math.round(progress)}%</span>
          </div>
          <ProgressBar value={progress} />
          <p className="mt-2 text-xs text-faint">Hasil akan terisi otomatis saat analisis selesai.</p>
        </Card>
      )}
      {data.status === "failed" && data.error && (
        <p role="alert" className="mb-5 flex items-start gap-2 rounded-2xl border border-red-500/25 bg-red-500/[0.06] px-4 py-3 text-sm text-red-200">
          <AlertTriangle size={17} className="mt-0.5 shrink-0" /> {data.error}
        </p>
      )}
      {cancel.isError && <p role="alert" className="mb-5 text-sm text-red-300">{cancel.error instanceof Error ? cancel.error.message : "Gagal membatalkan analisis."}</p>}

      <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div role="tablist" aria-label="Tab hasil analisis" className="flex gap-1 overflow-x-auto rounded-2xl border border-line bg-surface/80 p-1.5">
          {TABS.map((t) => (
            <button key={t.value} role="tab" aria-selected={tab === t.value} onClick={() => setTab(t.value)}
              className={cn("relative flex min-h-[40px] shrink-0 items-center gap-2 rounded-xl px-3.5 py-2 text-sm font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-violet-500",
                tab === t.value ? "text-white" : "text-muted hover:text-slate-100")}>
              {tab === t.value && <motion.span layoutId="result-tab" className="absolute inset-0 rounded-xl bg-gradient-to-r from-violet-600 to-blue-600" transition={{ type: "spring", damping: 30, stiffness: 350 }} />}
              <t.icon size={15} className="relative z-10" />
              <span className="relative z-10">{t.label}</span>
            </button>
          ))}
        </div>
        <ExportMenu key={tab} jobId={id} fileName={data.fileName} defaultScope={TAB_SCOPE[tab] ?? "complete"} />
      </div>

      <motion.div key={tab} initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.3 }}>
        {tab === "summary" && <SummaryTab job={data} />}
        {tab === "classes" && (
          <DataTableTab<ClassItem> queryKey={`classes-${id}`} fetcher={(s, p, ps) => api.classes(id, s, p, ps)}
            emptyTitle="Tidak ada class" searchPlaceholder="Cari class atau namespace…"
            columns={[
              { key: "name", label: "Class", value: (r) => r.name },
              { key: "namespace", label: "Namespace", mono: true, value: (r) => r.namespace },
              { key: "fieldCount", label: "Fields", value: (r) => r.fieldCount },
              { key: "methodCount", label: "Methods", value: (r) => r.methodCount },
            ]} />
        )}
        {tab === "methods" && (
          <DataTableTab<MethodItem> queryKey={`methods-${id}`} fetcher={(s, p, ps) => api.methods(id, s, p, ps)}
            emptyTitle="Tidak ada method" searchPlaceholder="Cari method, class, atau offset…"
            columns={[
              { key: "name", label: "Method", value: (r) => r.name },
              { key: "className", label: "Class", value: (r) => r.className },
              { key: "namespace", label: "Namespace", mono: true, value: (r) => r.namespace },
              { key: "returnType", label: "Return", mono: true, value: (r) => r.returnType },
              { key: "parameters", label: "Parameters", mono: true, value: (r) => r.parameters },
              { key: "offset", label: "Offset", mono: true, value: (r) => r.offset },
              { key: "rva", label: "RVA", mono: true, value: (r) => r.rva },
            ]} />
        )}
        {tab === "fields" && (
          <DataTableTab<FieldItem> queryKey={`fields-${id}`} fetcher={(s, p, ps) => api.fields(id, s, p, ps)}
            emptyTitle="Tidak ada field" searchPlaceholder="Cari field, class, atau tipe…"
            columns={[
              { key: "name", label: "Field", value: (r) => r.name },
              { key: "className", label: "Class", value: (r) => r.className },
              { key: "type", label: "Type", mono: true, value: (r) => r.type },
              { key: "offset", label: "Offset", mono: true, value: (r) => r.offset },
            ]} />
        )}
        {tab === "offsets" && (
          <DataTableTab<OffsetItem> queryKey={`offsets-${id}`} fetcher={(s, p, ps) => api.offsets(id, s, p, ps)}
            emptyTitle="Tidak ada offset" searchPlaceholder="Cari symbol, class, atau method…"
            columns={[
              { key: "symbol", label: "Symbol", mono: true, value: (r) => r.symbol },
              { key: "className", label: "Class", value: (r) => r.className },
              { key: "methodName", label: "Method", value: (r) => r.methodName },
              { key: "offset", label: "Offset", mono: true, value: (r) => r.offset },
              { key: "rva", label: "RVA", mono: true, value: (r) => r.rva },
              { key: "address", label: "Address", mono: true, value: (r) => r.address },
            ]} />
        )}
        {tab === "protection" && <ProtectionTab jobId={id} />}
        {tab === "raw" && <RawTab jobId={id} fileName={data.fileName} />}
      </motion.div>
    </div>
  );
}

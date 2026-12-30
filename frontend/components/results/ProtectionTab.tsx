"use client";
import { useQuery } from "@tanstack/react-query";
import { Lightbulb, ShieldAlert, ShieldCheck, ShieldQuestion } from "lucide-react";
import { Badge, Card, EmptyState, ErrorState, ProgressBar, Skeleton } from "@/components/ui";
import { api } from "@/services/api";
import { cn } from "@/lib/utils";

function statusMeta(status: string) {
  const s = status.toLowerCase();
  if (/(detect|present|found|active|yes|true)/.test(s)) return { icon: ShieldAlert, cls: "border-red-500/25 bg-red-500/10 text-red-300", label: status };
  if (/(not|none|absent|safe|no|false)/.test(s)) return { icon: ShieldCheck, cls: "border-emerald-500/25 bg-emerald-500/10 text-emerald-300", label: status };
  return { icon: ShieldQuestion, cls: "border-amber-500/25 bg-amber-500/10 text-amber-300", label: status || "unknown" };
}

export default function ProtectionTab({ jobId }: { jobId: string }) {
  const query = useQuery({ queryKey: ["protection", jobId], queryFn: () => api.protection(jobId) });

  if (query.isLoading) return <div className="grid gap-4 md:grid-cols-2">{Array.from({ length: 4 }).map((_, i) => <Skeleton key={i} className="h-44" />)}</div>;
  if (query.isError) return <Card><ErrorState message={query.error instanceof Error ? query.error.message : "Gagal memuat analisis proteksi."} onRetry={() => query.refetch()} /></Card>;
  const items = query.data?.items ?? [];
  if (items.length === 0) return <Card><EmptyState title="Tidak ada temuan proteksi" desc="Backend tidak mengembalikan item proteksi untuk job ini." /></Card>;

  return (
    <div className="grid gap-4 md:grid-cols-2">
      {items.map((item, i) => {
        const meta = statusMeta(item.status ?? "");
        const pct = Math.round((item.confidence ?? 0) <= 1 ? (item.confidence ?? 0) * 100 : item.confidence);
        return (
          <Card key={`${item.type}-${i}`} className="p-4 sm:p-5">
            <div className="flex items-start justify-between gap-3">
              <h3 className="font-semibold text-white">{item.type}</h3>
              <span className={cn("inline-flex shrink-0 items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium capitalize", meta.cls)}>
                <meta.icon size={13} /> {meta.label}
              </span>
            </div>
            <div className="mt-4 space-y-1.5">
              <div className="flex justify-between text-xs text-muted"><span>Confidence</span><span className="font-mono tabular-nums text-slate-200">{pct}%</span></div>
              <ProgressBar value={pct} />
            </div>
            {item.evidence && (
              <div className="mt-4">
                <p className="text-xs font-medium uppercase tracking-wide text-faint">Evidence</p>
                <p className="mt-1 break-words font-mono text-[13px] leading-relaxed text-slate-300">{item.evidence}</p>
              </div>
            )}
            {item.recommendation && (
              <p className="mt-4 flex items-start gap-2 rounded-xl border border-violet-500/20 bg-violet-500/[0.06] px-3.5 py-2.5 text-sm text-violet-100">
                <Lightbulb size={16} className="mt-0.5 shrink-0 text-violet-300" /> {item.recommendation}
              </p>
            )}
            <Badge className="mt-4">{item.type}</Badge>
          </Card>
        );
      })}
    </div>
  );
}

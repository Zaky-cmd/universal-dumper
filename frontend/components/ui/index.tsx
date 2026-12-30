"use client";
import { motion } from "framer-motion";
import { AlertTriangle, Inbox, Loader2, RefreshCw } from "lucide-react";
import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export function Card({ className, children }: { className?: string; children: ReactNode }) {
  return <div className={cn("rounded-2xl border border-line bg-surface/80 shadow-card backdrop-blur-sm", className)}>{children}</div>;
}

type BtnVariant = "primary" | "ghost" | "outline" | "danger";
export function Button({ variant = "primary", className, ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: BtnVariant }) {
  const styles: Record<BtnVariant, string> = {
    primary: "bg-gradient-to-r from-violet-600 to-blue-600 text-white hover:from-violet-500 hover:to-blue-500 shadow-glow",
    ghost: "text-muted hover:text-white hover:bg-white/5",
    outline: "border border-line text-slate-200 hover:bg-white/5 hover:border-violet-500/40",
    danger: "border border-red-500/30 text-red-300 hover:bg-red-500/10",
  };
  return <button {...props} className={cn("inline-flex min-h-[40px] items-center justify-center gap-2 rounded-xl px-4 py-2 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-violet-500", styles[variant], className)} />;
}

export function Input(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={cn("min-h-[40px] w-full rounded-xl border border-line bg-ink/60 px-3.5 py-2 text-sm text-slate-100 placeholder:text-faint focus:border-violet-500/60 focus:outline-none focus:ring-2 focus:ring-violet-500/30", props.className)} />;
}

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select {...props} className={cn("min-h-[40px] rounded-xl border border-line bg-surface-raised px-3 py-2 text-sm text-slate-100 focus:border-violet-500/60 focus:outline-none focus:ring-2 focus:ring-violet-500/30", props.className)} />;
}

const STATUS_STYLES: Record<string, string> = {
  completed: "bg-emerald-500/10 text-emerald-300 border-emerald-500/25",
  running: "bg-blue-500/10 text-blue-300 border-blue-500/25",
  uploading: "bg-blue-500/10 text-blue-300 border-blue-500/25",
  queued: "bg-amber-500/10 text-amber-300 border-amber-500/25",
  failed: "bg-red-500/10 text-red-300 border-red-500/25",
  cancelled: "bg-zinc-500/10 text-zinc-300 border-zinc-500/25",
};
export function StatusBadge({ status }: { status: string }) {
  const s = (status ?? "").toLowerCase();
  return (
    <span className={cn("inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium capitalize", STATUS_STYLES[s] ?? "bg-white/5 text-muted border-line")}>
      {(s === "running" || s === "uploading") && <span className="h-1.5 w-1.5 animate-pulseDot rounded-full bg-current" />}
      {status || "unknown"}
    </span>
  );
}

export function Badge({ children, className }: { children: ReactNode; className?: string }) {
  return <span className={cn("inline-flex items-center rounded-full border border-line bg-white/5 px-2.5 py-0.5 text-xs text-muted", className)}>{children}</span>;
}

export function ProgressBar({ value, className }: { value: number; className?: string }) {
  const pct = Math.max(0, Math.min(100, value ?? 0));
  return (
    <div className={cn("h-2 w-full overflow-hidden rounded-full bg-white/5", className)} role="progressbar" aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100}>
      <motion.div className="h-full rounded-full bg-gradient-to-r from-violet-500 via-fuchsia-500 to-blue-500" animate={{ width: `${pct}%` }} transition={{ duration: 0.4, ease: "easeOut" }} />
    </div>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={cn("animate-pulse rounded-xl bg-white/[0.06]", className)} aria-hidden />;
}

export function EmptyState({ title, desc, action }: { title: string; desc?: string; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-2 px-6 py-14 text-center">
      <span className="flex h-12 w-12 items-center justify-center rounded-2xl border border-line bg-white/[0.04] text-faint"><Inbox size={22} /></span>
      <p className="font-medium text-slate-200">{title}</p>
      {desc && <p className="max-w-md text-sm text-muted">{desc}</p>}
      {action}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="flex flex-col items-center gap-2 px-6 py-14 text-center" role="alert">
      <span className="flex h-12 w-12 items-center justify-center rounded-2xl border border-red-500/25 bg-red-500/10 text-red-300"><AlertTriangle size={22} /></span>
      <p className="font-medium text-slate-200">Terjadi kesalahan</p>
      <p className="max-w-md text-sm text-muted">{message}</p>
      {onRetry && <Button variant="outline" onClick={onRetry} className="mt-2"><RefreshCw size={15} /> Coba lagi</Button>}
    </div>
  );
}

export function Spinner({ label }: { label?: string }) {
  return <span className="inline-flex items-center gap-2 text-sm text-muted"><Loader2 size={16} className="animate-spin" />{label}</span>;
}

export function PageHeader({ title, desc, action }: { title: string; desc?: string; action?: ReactNode }) {
  return (
    <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.35 }} className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">{title}</h1>
        {desc && <p className="mt-1 max-w-2xl text-sm text-muted">{desc}</p>}
      </div>
      {action}
    </motion.div>
  );
}

export function Pagination({ page, pageSize, total, onPage }: { page: number; pageSize: number; total: number; onPage: (p: number) => void }) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  if (total === 0) return null;
  const from = (page - 1) * pageSize + 1;
  const to = Math.min(total, page * pageSize);
  const windowPages = Array.from({ length: pages }, (_, i) => i + 1).filter((p) => p === 1 || p === pages || Math.abs(p - page) <= 1);
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line px-4 py-3 text-sm text-muted">
      <span>Menampilkan {from}–{to} dari {total}</span>
      <div className="flex items-center gap-1">
        <Button variant="ghost" disabled={page <= 1} onClick={() => onPage(page - 1)} className="min-h-[34px] px-2.5">Sebelumnya</Button>
        {windowPages.map((p, i) => (
          <span key={p} className="flex items-center gap-1">
            {i > 0 && windowPages[i - 1] !== p - 1 && <span className="px-1 text-faint">…</span>}
            <button onClick={() => onPage(p)} aria-current={p === page ? "page" : undefined}
              className={cn("min-h-[34px] min-w-[34px] rounded-lg px-2 text-sm transition", p === page ? "bg-violet-600 text-white" : "text-muted hover:bg-white/5 hover:text-white")}>{p}</button>
          </span>
        ))}
        <Button variant="ghost" disabled={page >= pages} onClick={() => onPage(page + 1)} className="min-h-[34px] px-2.5">Berikutnya</Button>
      </div>
    </div>
  );
}

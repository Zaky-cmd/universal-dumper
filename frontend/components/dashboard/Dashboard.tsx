"use client";
import { motion } from "framer-motion";
import { Activity, Boxes, CheckCircle2, FileArchive, FunctionSquare, XCircle } from "lucide-react";
import Link from "next/link";
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Card, EmptyState, Skeleton, StatusBadge } from "@/components/ui";
import { formatBytes, formatDate, formatNumber, timeAgo } from "@/lib/utils";
import type { JobSummary, Stats } from "@/types";

export function StatCards({ stats }: { stats: Stats }) {
  const cards = [
    { label: "Total Analyses", value: stats.totalAnalyses, icon: Activity, tint: "text-violet-300 bg-violet-500/10 border-violet-500/25" },
    { label: "Successful", value: stats.successful, icon: CheckCircle2, tint: "text-emerald-300 bg-emerald-500/10 border-emerald-500/25" },
    { label: "Failed", value: stats.failed, icon: XCircle, tint: "text-red-300 bg-red-500/10 border-red-500/25" },
    { label: "Total Classes", value: stats.totalClasses, icon: Boxes, tint: "text-blue-300 bg-blue-500/10 border-blue-500/25" },
    { label: "Total Methods", value: stats.totalMethods, icon: FunctionSquare, tint: "text-cyan-300 bg-cyan-500/10 border-cyan-500/25" },
  ];
  return (
    <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-5">
      {cards.map((c, i) => (
        <motion.div key={c.label} initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: i * 0.06, duration: 0.35 }}>
          <Card className="h-full p-4 sm:p-5">
            <span className={`inline-flex h-10 w-10 items-center justify-center rounded-xl border ${c.tint}`}><c.icon size={19} /></span>
            <p className="mt-3 text-2xl font-bold tabular-nums text-white sm:text-3xl">{formatNumber(c.value)}</p>
            <p className="mt-0.5 text-xs font-medium uppercase tracking-wide text-faint">{c.label}</p>
          </Card>
        </motion.div>
      ))}
    </div>
  );
}

export function StatCardsSkeleton() {
  return <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-5">{Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="h-[132px]" />)}</div>;
}

export function ActivityChart({ stats }: { stats: Stats }) {
  const data = (stats.activity ?? []).map((a) => ({
    date: new Date(a.date).toLocaleDateString("id-ID", { day: "numeric", month: "short" }),
    count: a.count,
  }));
  return (
    <Card className="p-4 sm:p-5">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <h2 className="font-semibold text-white">Aktivitas Analisis</h2>
          <p className="text-xs text-faint">Jumlah analisis per hari dari backend</p>
        </div>
      </div>
      {data.length === 0 ? (
        <EmptyState title="Belum ada aktivitas" desc="Chart akan terisi setelah analisis pertama dijalankan." />
      ) : (
        <div className="h-[260px] w-full">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data} margin={{ top: 4, right: 8, bottom: 0, left: -18 }}>
              <defs>
                <linearGradient id="actFill" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#8B5CF6" stopOpacity={0.45} />
                  <stop offset="100%" stopColor="#3B82F6" stopOpacity={0.02} />
                </linearGradient>
              </defs>
              <CartesianGrid stroke="rgba(255,255,255,0.06)" vertical={false} />
              <XAxis dataKey="date" tick={{ fill: "#6B7280", fontSize: 12 }} axisLine={false} tickLine={false} />
              <YAxis allowDecimals={false} tick={{ fill: "#6B7280", fontSize: 12 }} axisLine={false} tickLine={false} />
              <Tooltip contentStyle={{ background: "#151822", border: "1px solid rgba(255,255,255,0.1)", borderRadius: 12, color: "#E2E8F0" }} labelStyle={{ color: "#9AA3B2" }} />
              <Area type="monotone" dataKey="count" name="Analisis" stroke="#A78BFA" strokeWidth={2.5} fill="url(#actFill)" />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      )}
    </Card>
  );
}

export function RecentList({ title, jobs, showFiles }: { title: string; jobs: JobSummary[]; showFiles?: boolean }) {
  return (
    <Card className="overflow-hidden">
      <div className="flex items-center justify-between border-b border-line px-4 py-3.5 sm:px-5">
        <h2 className="font-semibold text-white">{title}</h2>
        <Link href="/history" className="text-xs font-medium text-violet-300 hover:text-violet-200">Lihat semua</Link>
      </div>
      {jobs.length === 0 ? (
        <EmptyState title="Belum ada analisis" desc="Mulai analisis pertamamu untuk melihat riwayat di sini."
          action={<Link href="/analysis/new" className="mt-2 inline-flex min-h-[40px] items-center rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-4 py-2 text-sm font-medium text-white">New Analysis</Link>} />
      ) : (
        <ul className="divide-y divide-line">
          {jobs.slice(0, 6).map((j) => (
            <li key={j.id}>
              <Link href={`/analysis/${j.id}`} className="flex items-center gap-3 px-4 py-3 transition hover:bg-white/[0.03] sm:px-5">
                <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-line bg-white/[0.04] text-violet-300"><FileArchive size={18} /></span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium text-slate-100">{j.fileName}</span>
                  <span className="block truncate text-xs text-faint">
                    {showFiles ? `${formatBytes(j.fileSize)} · ${formatDate(j.createdAt)}` : `${j.engine || j.analysisType || "—"} · ${formatNumber(j.classCount)} classes · ${formatNumber(j.methodCount)} methods · ${timeAgo(j.createdAt)}`}
                  </span>
                </span>
                <StatusBadge status={j.status} />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}

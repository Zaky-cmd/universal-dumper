"use client";
import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import Link from "next/link";
import JobTable, { JobTableSkeleton } from "@/components/analysis/JobTable";
import { Card, ErrorState, PageHeader } from "@/components/ui";
import { api } from "@/services/api";

export default function HistoryPage() {
  const history = useQuery({ queryKey: ["history"], queryFn: api.history });
  return (
    <div>
      <PageHeader title="Dump History" desc="Semua analisis yang pernah dijalankan. Buka hasil untuk masuk ke workspace, atau hapus yang tidak diperlukan."
        action={<Link href="/analysis/new" className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-5 py-2.5 text-sm font-medium text-white shadow-glow transition hover:from-violet-500 hover:to-blue-500"><Plus size={17} /> New Analysis</Link>} />
      {history.isLoading && <JobTableSkeleton />}
      {history.isError && <Card><ErrorState message={history.error instanceof Error ? history.error.message : "Gagal memuat riwayat."} onRetry={() => history.refetch()} /></Card>}
      {history.data && <JobTable jobs={history.data.items ?? []} />}
    </div>
  );
}

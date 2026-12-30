"use client";
import { useQuery } from "@tanstack/react-query";
import { Plus, type LucideIcon } from "lucide-react";
import Link from "next/link";
import JobTable, { JobTableSkeleton } from "./JobTable";
import { Card, ErrorState, PageHeader } from "@/components/ui";
import { api } from "@/services/api";
import type { AnalysisType, JobSummary } from "@/types";

export default function TypeLanding({ title, desc, icon: Icon, uploadType, filter, features }: {
  title: string;
  desc: string;
  icon: LucideIcon;
  uploadType: AnalysisType;
  filter: (j: JobSummary) => boolean;
  features: string[];
}) {
  const history = useQuery({ queryKey: ["history"], queryFn: api.history });
  const jobs = (history.data?.items ?? []).filter(filter);

  return (
    <div>
      <PageHeader title={title} desc={desc}
        action={<Link href={`/analysis/new?type=${uploadType}`} className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-5 py-2.5 text-sm font-medium text-white shadow-glow transition hover:from-violet-500 hover:to-blue-500"><Plus size={17} /> Upload & Analisis</Link>} />
      <Card className="mb-4 p-4 sm:mb-5 sm:p-5">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
          <span className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-violet-600/30 to-blue-600/20 text-violet-300"><Icon size={27} /></span>
          <ul className="grid flex-1 gap-2 text-sm text-muted sm:grid-cols-2">
            {features.map((f) => <li key={f} className="flex items-start gap-2"><span className="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-violet-400" />{f}</li>)}
          </ul>
        </div>
      </Card>
      <h2 className="mb-3 font-semibold text-white">Riwayat Terkait</h2>
      {history.isLoading && <JobTableSkeleton />}
      {history.isError && <Card><ErrorState message={history.error instanceof Error ? history.error.message : "Gagal memuat riwayat."} onRetry={() => history.refetch()} /></Card>}
      {history.data && <JobTable jobs={jobs} />}
    </div>
  );
}

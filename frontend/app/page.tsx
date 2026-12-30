"use client";
import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import Link from "next/link";
import { ActivityChart, RecentList, StatCards, StatCardsSkeleton } from "@/components/dashboard/Dashboard";
import { Card, ErrorState, PageHeader, Skeleton } from "@/components/ui";
import { api } from "@/services/api";

export default function OverviewPage() {
  const stats = useQuery({ queryKey: ["stats"], queryFn: api.stats });
  const recent = stats.data?.recent ?? [];

  return (
    <div>
      <PageHeader title="Overview" desc="Ringkasan workspace reverse engineering — statistik langsung dari backend, tanpa data dummy."
        action={<Link href="/analysis/new" className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-5 py-2.5 text-sm font-medium text-white shadow-glow transition hover:from-violet-500 hover:to-blue-500"><Plus size={17} /> New Analysis</Link>} />

      {stats.isLoading && (
        <div className="space-y-4">
          <StatCardsSkeleton />
          <div className="grid gap-4 xl:grid-cols-5"><Skeleton className="h-[340px] xl:col-span-3" /><Skeleton className="h-[340px] xl:col-span-2" /></div>
        </div>
      )}
      {stats.isError && (
        <Card><ErrorState message={stats.error instanceof Error ? stats.error.message : "Gagal memuat statistik."} onRetry={() => stats.refetch()} /></Card>
      )}
      {stats.data && (
        <div className="space-y-4 sm:space-y-5">
          <StatCards stats={stats.data} />
          <div className="grid gap-4 sm:gap-5 xl:grid-cols-5">
            <div className="xl:col-span-3"><ActivityChart stats={stats.data} /></div>
            <div className="xl:col-span-2"><RecentList title="Recent Analysis" jobs={recent} /></div>
          </div>
          <RecentList title="Recent Files" jobs={recent} showFiles />
        </div>
      )}
    </div>
  );
}

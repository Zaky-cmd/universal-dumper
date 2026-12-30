"use client";
import { useQuery } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, ArrowUpDown, Check, Copy, Search } from "lucide-react";
import { useMemo, useState } from "react";
import { Card, EmptyState, ErrorState, Input, Pagination, Select, Skeleton } from "@/components/ui";
import { useDebounce, usePreferences } from "@/hooks";
import { cn, copyText } from "@/lib/utils";
import type { Paged } from "@/types";

export interface Column<T> { key: string; label: string; mono?: boolean; value: (row: T) => string | number }

export default function DataTableTab<T>({ queryKey, fetcher, columns, emptyTitle, searchPlaceholder }: {
  queryKey: string;
  fetcher: (search: string, page: number, pageSize: number) => Promise<Paged<T>>;
  columns: Column<T>[];
  emptyTitle: string;
  searchPlaceholder: string;
}) {
  const { prefs, update } = usePreferences();
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [sortKey, setSortKey] = useState<string | null>(null);
  const [sortDir, setSortDir] = useState<1 | -1>(1);
  const [copiedCell, setCopiedCell] = useState<string | null>(null);
  const debounced = useDebounce(search);

  const query = useQuery({
    queryKey: [queryKey, debounced, page, prefs.pageSize],
    queryFn: () => fetcher(debounced, page, prefs.pageSize),
    placeholderData: (prev) => prev,
  });

  const rows = useMemo(() => {
    const items = [...(query.data?.items ?? [])];
    if (!sortKey) return items;
    const col = columns.find((c) => c.key === sortKey);
    if (!col) return items;
    return items.sort((a, b) => {
      const va = col.value(a); const vb = col.value(b);
      const cmp = typeof va === "number" && typeof vb === "number" ? va - vb : String(va).localeCompare(String(vb));
      return cmp * sortDir;
    });
  }, [query.data, sortKey, sortDir, columns]);

  const toggleSort = (key: string) => {
    if (sortKey === key) setSortDir((d) => (d === 1 ? -1 : 1));
    else { setSortKey(key); setSortDir(1); }
  };

  const copyCell = async (text: string, id: string) => {
    if (await copyText(text)) { setCopiedCell(id); setTimeout(() => setCopiedCell(null), 1500); }
  };

  return (
    <Card className="overflow-hidden">
      <div className="flex flex-col gap-3 border-b border-line p-4 sm:flex-row sm:items-center">
        <div className="relative flex-1">
          <Search size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-faint" />
          <Input value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} placeholder={searchPlaceholder} className="pl-10" aria-label={searchPlaceholder} />
        </div>
        <label className="flex items-center gap-2 text-sm text-muted">
          Per halaman
          <Select value={prefs.pageSize} onChange={(e) => { update({ pageSize: Number(e.target.value) }); setPage(1); }} aria-label="Jumlah baris per halaman">
            {[10, 25, 50, 100].map((n) => <option key={n} value={n}>{n}</option>)}
          </Select>
        </label>
      </div>

      {query.isLoading && <div className="space-y-3 p-4">{Array.from({ length: 6 }).map((_, i) => <Skeleton key={i} className="h-11" />)}</div>}
      {query.isError && <ErrorState message={query.error instanceof Error ? query.error.message : "Gagal memuat data."} onRetry={() => query.refetch()} />}
      {query.data && rows.length === 0 && (
        <EmptyState title={debounced ? "Tidak ada hasil untuk pencarian ini" : emptyTitle}
          desc={debounced ? "Coba kata kunci lain." : "Backend tidak mengembalikan data untuk bagian ini."} />
      )}
      {query.data && rows.length > 0 && (
        <>
          <div className={cn("overflow-x-auto", query.isFetching && "opacity-70 transition-opacity")}>
            <table className="w-full min-w-[720px] text-left text-sm">
              <thead>
                <tr className="border-b border-line text-xs uppercase tracking-wide text-faint">
                  {columns.map((c) => (
                    <th key={c.key} className="px-4 py-3 font-medium">
                      <button onClick={() => toggleSort(c.key)} className="inline-flex items-center gap-1.5 transition hover:text-slate-200" aria-label={`Urutkan berdasarkan ${c.label}`}>
                        {c.label}
                        {sortKey === c.key ? (sortDir === 1 ? <ArrowUp size={13} /> : <ArrowDown size={13} />) : <ArrowUpDown size={13} className="opacity-40" />}
                      </button>
                    </th>
                  ))}
                  <th className="px-4 py-3 text-right font-medium">Copy</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {rows.map((row, ri) => (
                  <tr key={ri} className="transition hover:bg-white/[0.02]">
                    {columns.map((c) => (
                      <td key={c.key} className={cn("max-w-[320px] truncate px-4 py-3 text-slate-200", c.mono && "font-mono text-[13px] text-cyan-200")} title={String(c.value(row))}>
                        {String(c.value(row) ?? "—") || "—"}
                      </td>
                    ))}
                    <td className="px-4 py-3 text-right">
                      <button onClick={() => copyCell(columns.map((c) => `${c.label}: ${c.value(row)}`).join("\n"), `${ri}`)}
                        aria-label="Salin baris" className="rounded-lg p-2 text-muted transition hover:bg-white/5 hover:text-white">
                        {copiedCell === `${ri}` ? <Check size={15} className="text-emerald-400" /> : <Copy size={15} />}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination page={page} pageSize={prefs.pageSize} total={query.data.total} onPage={setPage} />
        </>
      )}
    </Card>
  );
}

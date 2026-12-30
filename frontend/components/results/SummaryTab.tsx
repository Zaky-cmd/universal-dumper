"use client";
import { Boxes, Braces, Cpu, FileCode2, FunctionSquare, Layers, Package, ScanSearch, Type } from "lucide-react";
import { Badge, Card } from "@/components/ui";
import { formatBytes, formatDate, formatDuration, formatNumber } from "@/lib/utils";
import type { JobDetail } from "@/types";

export default function SummaryTab({ job }: { job: JobDetail }) {
  const s = job.summary;
  const info: [string, string][] = [
    ["Application", s?.applicationName || "—"],
    ["Package", s?.packageName || "—"],
    ["Engine", s?.engine || "—"],
    ["Architecture", s?.architecture || "—"],
    ["Binary Format", s?.binaryFormat || "—"],
    ["File", `${job.fileName} (${formatBytes(job.fileSize)})`],
    ["Analysis Type", job.analysisType || "—"],
    ["Created", formatDate(job.createdAt)],
    ["Duration", formatDuration(job.durationMs)],
  ];
  const counts = [
    { label: "Sections", value: s?.sectionCount ?? 0, icon: Layers },
    { label: "Symbols", value: s?.symbolCount ?? 0, icon: Braces },
    { label: "Strings", value: s?.stringCount ?? 0, icon: Type },
    { label: "Classes", value: s?.classCount ?? 0, icon: Boxes },
    { label: "Methods", value: s?.methodCount ?? 0, icon: FunctionSquare },
    { label: "Fields", value: s?.fieldCount ?? 0, icon: FileCode2 },
  ];
  const report = s?.detectionReport ?? [];

  return (
    <div className="space-y-4 sm:space-y-5">
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
        {counts.map((c) => (
          <Card key={c.label} className="p-4">
            <c.icon size={18} className="text-violet-300" />
            <p className="mt-2 text-xl font-bold tabular-nums text-white">{formatNumber(c.value)}</p>
            <p className="text-xs uppercase tracking-wide text-faint">{c.label}</p>
          </Card>
        ))}
      </div>
      <div className="grid gap-4 sm:gap-5 xl:grid-cols-2">
        <Card className="p-4 sm:p-5">
          <h3 className="mb-3 flex items-center gap-2 font-semibold text-white"><Package size={17} className="text-violet-300" /> Informasi Binary</h3>
          <dl className="divide-y divide-line">
            {info.map(([k, v]) => (
              <div key={k} className="flex items-start justify-between gap-4 py-2.5 text-sm">
                <dt className="shrink-0 text-muted">{k}</dt>
                <dd className="break-all text-right font-medium text-slate-100">{v}</dd>
              </div>
            ))}
          </dl>
        </Card>
        <Card className="p-4 sm:p-5">
          <h3 className="mb-3 flex items-center gap-2 font-semibold text-white"><ScanSearch size={17} className="text-violet-300" /> Detection Report</h3>
          {report.length === 0 ? (
            <p className="text-sm text-muted">Backend tidak mengembalikan laporan deteksi untuk job ini.</p>
          ) : (
            <ul className="space-y-2.5">
              {report.map((item, i) => (
                <li key={i} className="rounded-xl border border-line bg-white/[0.02] px-3.5 py-3 text-sm">
                  {typeof item === "string" ? (
                    <span className="text-slate-200">{item}</span>
                  ) : (
                    <div className="flex flex-wrap items-center gap-2">
                      <Cpu size={15} className="shrink-0 text-faint" />
                      <span className="font-medium text-slate-100">{String(item.label ?? item.name ?? "Deteksi")}</span>
                      {item.value != null && <Badge>{String(item.value)}</Badge>}
                      {typeof item.confidence === "number" && <Badge className="border-violet-500/30 text-violet-200">{Math.round(item.confidence <= 1 ? item.confidence * 100 : item.confidence)}% confidence</Badge>}
                      {item.detail != null && <span className="w-full text-xs text-muted">{String(item.detail)}</span>}
                    </div>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>
    </div>
  );
}

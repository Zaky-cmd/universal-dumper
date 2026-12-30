"use client";
import { useQueryClient } from "@tanstack/react-query";
import { Ban, Play, RotateCcw } from "lucide-react";
import { useSearchParams } from "next/navigation";
import { Suspense, useMemo, useRef, useState } from "react";
import JobProgressCard from "@/components/analysis/JobProgressCard";
import { Button, Card, PageHeader, Skeleton } from "@/components/ui";
import { AnalysisTypePicker, Dropzone, PickedFileList, UploadProgress, validateFile, type PickedFile } from "@/components/upload/Upload";
import { usePreferences } from "@/hooks";
import { formatBytes } from "@/lib/utils";
import { uploadFiles, api, type UploadHandle } from "@/services/api";
import { ANALYSIS_TYPES, type AnalysisType, type JobSummary } from "@/types";

type Phase = "idle" | "uploading" | "analyzing" | "done" | "error";

function NewAnalysisInner() {
  const searchParams = useSearchParams();
  const { prefs } = usePreferences();
  const queryClient = useQueryClient();
  const paramType = searchParams.get("type");
  const initialType = (ANALYSIS_TYPES.some((t) => t.value === paramType) ? paramType : prefs.defaultAnalysisType) as AnalysisType;

  const [items, setItems] = useState<PickedFile[]>([]);
  const [analysisType, setAnalysisType] = useState<AnalysisType>(initialType);
  const [phase, setPhase] = useState<Phase>("idle");
  const [uploadPct, setUploadPct] = useState(0);
  const [jobs, setJobs] = useState<JobSummary[]>([]);
  const [error, setError] = useState<string | null>(null);
  const uploadRef = useRef<UploadHandle | null>(null);

  const valid = useMemo(() => items.filter((i) => !i.error), [items]);
  const totalSize = valid.reduce((s, i) => s + i.file.size, 0);
  const busy = phase === "uploading" || phase === "analyzing";

  const addFiles = (files: File[]) => {
    setError(null);
    setItems((prev) => {
      const keys = new Set(prev.map((p) => `${p.file.name}:${p.file.size}`));
      const next = files.filter((f) => !keys.has(`${f.name}:${f.size}`)).map((file) => ({ file, error: validateFile(file) }));
      return [...prev, ...next];
    });
  };

  const start = async () => {
    if (valid.length === 0) return;
    setError(null); setJobs([]); setUploadPct(0); setPhase("uploading");
    const handle = uploadFiles(valid.map((v) => v.file), analysisType, setUploadPct);
    uploadRef.current = handle;
    try {
      const { jobs: uploaded } = await handle.promise;
      setJobs(uploaded);
      setPhase("analyzing");
      // Mulai analisis untuk tiap job; kegagalan satu job tidak menggagalkan yang lain.
      const results = await Promise.allSettled(uploaded.map((j) => api.analyze(j.id, analysisType)));
      const failures = results.filter((r) => r.status === "rejected");
      if (failures.length === uploaded.length && uploaded.length > 0) {
        const first = failures[0] as PromiseRejectedResult;
        setError(first.reason instanceof Error ? first.reason.message : "Gagal memulai analisis.");
        setPhase("error");
      } else {
        if (failures.length > 0) setError(`${failures.length} dari ${uploaded.length} job gagal dimulai.`);
        setPhase("done");
      }
      queryClient.invalidateQueries({ queryKey: ["history"] });
      queryClient.invalidateQueries({ queryKey: ["stats"] });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Upload gagal.");
      setPhase("error");
    } finally {
      uploadRef.current = null;
    }
  };

  const reset = () => { setItems([]); setJobs([]); setError(null); setPhase("idle"); setUploadPct(0); };

  return (
    <div>
      <PageHeader title="New Analysis" desc="Upload binary untuk di-dump dan dianalisis. Progress upload dan analisis ditampilkan secara real-time." />
      <div className="grid gap-4 sm:gap-5 xl:grid-cols-5">
        <div className="space-y-4 sm:space-y-5 xl:col-span-3">
          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 font-semibold text-white">1. Pilih File</h2>
            <Dropzone onFiles={addFiles} disabled={busy} />
            {items.length > 0 && (
              <div className="mt-4">
                <PickedFileList items={items} disabled={busy} onRemove={(i) => setItems((p) => p.filter((_, x) => x !== i))} />
              </div>
            )}
          </Card>
          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 font-semibold text-white">2. Tipe Analisis</h2>
            <AnalysisTypePicker value={analysisType} onChange={setAnalysisType} disabled={busy} />
          </Card>
        </div>

        <div className="space-y-4 sm:space-y-5 xl:col-span-2">
          <Card className="p-4 sm:p-5">
            <h2 className="mb-3 font-semibold text-white">3. Jalankan</h2>
            <dl className="space-y-2 text-sm">
              <div className="flex justify-between"><dt className="text-muted">File valid</dt><dd className="font-medium text-white">{valid.length} / {items.length}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Total ukuran</dt><dd className="font-medium text-white">{formatBytes(totalSize)}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Tipe</dt><dd className="font-medium text-white">{ANALYSIS_TYPES.find((t) => t.value === analysisType)?.label}</dd></div>
            </dl>
            {phase === "uploading" && <div className="mt-4"><UploadProgress pct={uploadPct} label="Mengupload file…" /></div>}
            {phase === "analyzing" && <p className="mt-4 text-sm text-muted" aria-live="polite">Upload selesai. Memulai analisis di backend…</p>}
            {error && <p role="alert" className="mt-4 rounded-xl border border-red-500/25 bg-red-500/[0.06] px-3.5 py-2.5 text-sm text-red-200">{error}</p>}
            <div className="mt-5 flex flex-wrap gap-2">
              <Button disabled={valid.length === 0 || busy} onClick={start} className="flex-1">
                <Play size={16} /> {phase === "uploading" ? "Mengupload…" : phase === "analyzing" ? "Memulai…" : "Start Analysis"}
              </Button>
              {phase === "uploading" && (
                <Button variant="danger" onClick={() => uploadRef.current?.abort()}><Ban size={15} /> Batalkan Upload</Button>
              )}
              {(phase === "done" || phase === "error") && (
                <Button variant="outline" onClick={reset}><RotateCcw size={15} /> Analisis Baru</Button>
              )}
            </div>
          </Card>

          {jobs.length > 0 && (
            <div className="space-y-3">
              <h2 className="font-semibold text-white">Progress Analisis</h2>
              {jobs.map((j) => <JobProgressCard key={j.id} job={j} />)}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default function NewAnalysisPage() {
  return (
    <Suspense fallback={<div className="space-y-4"><Skeleton className="h-10 w-64" /><Skeleton className="h-[420px]" /></div>}>
      <NewAnalysisInner />
    </Suspense>
  );
}

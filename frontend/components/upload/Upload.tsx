"use client";
import { motion } from "framer-motion";
import { AlertCircle, CheckCircle2, FileArchive, FolderOpen, Trash2, UploadCloud } from "lucide-react";
import { useRef, useState, type DragEvent } from "react";
import { Button, ProgressBar } from "@/components/ui";
import { formatBytes, cn } from "@/lib/utils";
import { ACCEPTED_EXTENSIONS, ANALYSIS_TYPES, MAX_FILE_SIZE, type AnalysisType } from "@/types";

export interface PickedFile { file: File; error?: string }

export function validateFile(file: File): string | undefined {
  const lower = file.name.toLowerCase();
  if (!ACCEPTED_EXTENSIONS.some((ext) => lower.endsWith(ext)))
    return `Ekstensi tidak didukung. Gunakan ${ACCEPTED_EXTENSIONS.join(", ").toUpperCase()}.`;
  if (file.size === 0) return "File kosong (0 byte).";
  if (file.size > MAX_FILE_SIZE) return `Melebihi batas ${formatBytes(MAX_FILE_SIZE)}.`;
  return undefined;
}

export function Dropzone({ onFiles, disabled }: { onFiles: (files: File[]) => void; disabled?: boolean }) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const onDrop = (e: DragEvent) => {
    e.preventDefault(); setDragging(false);
    if (!disabled) onFiles(Array.from(e.dataTransfer.files));
  };
  return (
    <div
      onDragOver={(e) => { e.preventDefault(); setDragging(true); }}
      onDragLeave={() => setDragging(false)}
      onDrop={onDrop}
      className={cn("flex flex-col items-center gap-3 rounded-2xl border-2 border-dashed px-6 py-12 text-center transition",
        dragging ? "border-violet-500 bg-violet-500/[0.07]" : "border-white/12 bg-white/[0.02] hover:border-violet-500/40")}
    >
      <motion.span animate={dragging ? { scale: 1.12, y: -4 } : { scale: 1, y: 0 }}
        className="flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-violet-600/30 to-blue-600/20 text-violet-300">
        <UploadCloud size={30} />
      </motion.span>
      <div>
        <p className="font-semibold text-white">Tarik & letakkan file di sini</p>
        <p className="mt-1 text-sm text-muted">APK, SO, ELF, DEX, DLL, EXE, atau DAT — bisa banyak file sekaligus, maks {formatBytes(MAX_FILE_SIZE)} per file.</p>
      </div>
      <Button variant="outline" disabled={disabled} onClick={() => inputRef.current?.click()}>
        <FolderOpen size={16} /> Browse Files
      </Button>
      <input ref={inputRef} type="file" multiple hidden accept={ACCEPTED_EXTENSIONS.join(",")}
        onChange={(e) => { onFiles(Array.from(e.target.files ?? [])); e.target.value = ""; }} />
    </div>
  );
}

export function PickedFileList({ items, onRemove, disabled }: { items: PickedFile[]; onRemove: (i: number) => void; disabled?: boolean }) {
  if (items.length === 0) return null;
  return (
    <ul className="space-y-2">
      {items.map((it, i) => (
        <motion.li key={`${it.file.name}-${it.file.size}-${i}`} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }}
          className={cn("flex items-center gap-3 rounded-xl border px-3.5 py-3", it.error ? "border-red-500/30 bg-red-500/[0.05]" : "border-line bg-white/[0.02]")}>
          <span className={cn("flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border", it.error ? "border-red-500/25 text-red-300" : "border-line text-violet-300")}>
            {it.error ? <AlertCircle size={18} /> : <FileArchive size={18} />}
          </span>
          <span className="min-w-0 flex-1">
            <span className="block truncate text-sm font-medium text-slate-100">{it.file.name}</span>
            <span className={cn("block text-xs", it.error ? "text-red-300" : "text-faint")}>{it.error ?? formatBytes(it.file.size)}</span>
          </span>
          {!it.error && <CheckCircle2 size={17} className="shrink-0 text-emerald-400" />}
          <button onClick={() => onRemove(i)} disabled={disabled} aria-label={`Hapus ${it.file.name}`}
            className="shrink-0 rounded-lg p-2 text-muted transition hover:bg-red-500/10 hover:text-red-300 disabled:opacity-40"><Trash2 size={16} /></button>
        </motion.li>
      ))}
    </ul>
  );
}

export function AnalysisTypePicker({ value, onChange, disabled }: { value: AnalysisType; onChange: (v: AnalysisType) => void; disabled?: boolean }) {
  return (
    <div role="radiogroup" aria-label="Tipe analisis" className="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
      {ANALYSIS_TYPES.map((t) => {
        const active = value === t.value;
        return (
          <button key={t.value} role="radio" aria-checked={active} disabled={disabled} onClick={() => onChange(t.value)}
            className={cn("rounded-2xl border p-4 text-left transition disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-violet-500",
              active ? "border-violet-500/60 bg-violet-500/[0.08] shadow-glow" : "border-line bg-white/[0.02] hover:border-white/20 hover:bg-white/[0.04]")}>
            <span className="flex items-center justify-between gap-2">
              <span className={cn("font-semibold", active ? "text-white" : "text-slate-200")}>{t.label}</span>
              <span className={cn("flex h-5 w-5 items-center justify-center rounded-full border", active ? "border-violet-400 bg-violet-500" : "border-white/25")}>
                {active && <span className="h-2 w-2 rounded-full bg-white" />}
              </span>
            </span>
            <span className="mt-1 block text-xs leading-relaxed text-muted">{t.desc}</span>
          </button>
        );
      })}
    </div>
  );
}

export function UploadProgress({ pct, label }: { pct: number; label: string }) {
  return (
    <div className="space-y-2" aria-live="polite">
      <div className="flex items-center justify-between text-sm">
        <span className="text-muted">{label}</span>
        <span className="font-mono font-semibold tabular-nums text-white">{pct}%</span>
      </div>
      <ProgressBar value={pct} />
    </div>
  );
}

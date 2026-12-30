"use client";
import { Check, Copy, Download } from "lucide-react";
import { useState } from "react";
import { Button, Select } from "@/components/ui";
import { copyText, downloadBlob } from "@/lib/utils";
import { api } from "@/services/api";
import type { ExportFormat, ExportScope } from "@/types";

export default function ExportMenu({ jobId, fileName, defaultScope = "complete" }: { jobId: string; fileName: string; defaultScope?: ExportScope }) {
  const [format, setFormat] = useState<ExportFormat>("txt");
  const [scope, setScope] = useState<ExportScope>(defaultScope);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const base = fileName.replace(/\.[^.]+$/, "") || "dump";

  const download = async () => {
    setBusy(true); setError(null);
    try {
      const blob = await api.exportBlob(jobId, format, scope);
      downloadBlob(blob, `${base}-${scope}.${format}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Export gagal.");
    } finally { setBusy(false); }
  };

  const copyUrl = async () => {
    const ok = await copyText(api.exportUrl(jobId, format, scope));
    setCopied(ok);
    if (ok) setTimeout(() => setCopied(false), 2000);
    else setError("Gagal menyalin URL export.");
  };

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Select value={scope} onChange={(e) => setScope(e.target.value as ExportScope)} aria-label="Scope export">
        <option value="complete">Complete</option>
        <option value="classes">Classes</option>
        <option value="methods">Methods</option>
        <option value="fields">Fields</option>
        <option value="offsets">Offsets</option>
      </Select>
      <Select value={format} onChange={(e) => setFormat(e.target.value as ExportFormat)} aria-label="Format export">
        <option value="txt">TXT</option>
        <option value="json">JSON</option>
        <option value="csv">CSV</option>
        <option value="hpp">HPP (C++)</option>
      </Select>
      <Button onClick={download} disabled={busy}><Download size={15} /> {busy ? "Menyiapkan…" : "Export"}</Button>
      <Button variant="outline" onClick={copyUrl} aria-label="Salin URL export">
        {copied ? <Check size={15} className="text-emerald-400" /> : <Copy size={15} />}
        {copied ? "Tersalin" : "Copy URL"}
      </Button>
      {error && <p role="alert" className="w-full text-xs text-red-300">{error}</p>}
    </div>
  );
}

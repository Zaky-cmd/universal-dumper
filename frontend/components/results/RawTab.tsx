"use client";
import { useQuery } from "@tanstack/react-query";
import { Check, Copy, Download, WrapText } from "lucide-react";
import dynamic from "next/dynamic";
import { useState } from "react";
import { Button, Card, EmptyState, ErrorState, Skeleton } from "@/components/ui";
import { usePreferences } from "@/hooks";
import { copyText, downloadBlob } from "@/lib/utils";
import { api } from "@/services/api";

const Editor = dynamic(() => import("@monaco-editor/react"), {
  ssr: false,
  loading: () => <Skeleton className="h-[520px] rounded-none" />,
});

export default function RawTab({ jobId, fileName }: { jobId: string; fileName: string }) {
  const { prefs, update } = usePreferences();
  const [copied, setCopied] = useState(false);
  const query = useQuery({ queryKey: ["raw", jobId], queryFn: () => api.raw(jobId) });
  const content = query.data?.content ?? "";

  if (query.isLoading) return <Card className="overflow-hidden"><Skeleton className="h-[560px] rounded-none" /></Card>;
  if (query.isError) return <Card><ErrorState message={query.error instanceof Error ? query.error.message : "Gagal memuat raw output."} onRetry={() => query.refetch()} /></Card>;
  if (!content) return <Card><EmptyState title="Raw output kosong" desc="Backend tidak mengembalikan konten raw untuk job ini." /></Card>;

  return (
    <Card className="overflow-hidden">
      <div className="flex flex-wrap items-center gap-2 border-b border-line px-4 py-3">
        <span className="mr-auto font-mono text-xs text-faint">{content.split("\n").length.toLocaleString("id-ID")} baris</span>
        <Button variant="ghost" onClick={() => update({ rawWordWrap: !prefs.rawWordWrap })} aria-pressed={prefs.rawWordWrap}>
          <WrapText size={15} /> Word Wrap {prefs.rawWordWrap ? "On" : "Off"}
        </Button>
        <Button variant="outline" onClick={async () => { if (await copyText(content)) { setCopied(true); setTimeout(() => setCopied(false), 2000); } }}>
          {copied ? <Check size={15} className="text-emerald-400" /> : <Copy size={15} />} {copied ? "Tersalin" : "Copy"}
        </Button>
        <Button variant="outline" onClick={() => downloadBlob(new Blob([content], { type: "text/plain" }), `${fileName.replace(/\.[^.]+$/, "") || "dump"}-raw.txt`)}>
          <Download size={15} /> Download .txt
        </Button>
      </div>
      <Editor
        height="560px"
        language="cpp"
        theme="vs-dark"
        value={content}
        options={{
          readOnly: true,
          minimap: { enabled: true },
          wordWrap: prefs.rawWordWrap ? "on" : "off",
          fontSize: 13,
          fontFamily: "'JetBrains Mono', ui-monospace, monospace",
          scrollBeyondLastLine: false,
          automaticLayout: true,
          padding: { top: 12 },
        }}
      />
    </Card>
  );
}

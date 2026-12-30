"use client";
import { useQueryClient } from "@tanstack/react-query";
import { Check, Copy, Database, HardDrive, RotateCcw, Server, SlidersHorizontal, Trash2 } from "lucide-react";
import { useState } from "react";
import { Button, Card, PageHeader, Select } from "@/components/ui";
import { usePreferences } from "@/hooks";
import { clearPreferences, DEFAULT_PREFERENCES } from "@/lib/preferences";
import { copyText, formatBytes } from "@/lib/utils";
import { API_BASE_URL } from "@/services/api";
import { ACCEPTED_EXTENSIONS, ANALYSIS_TYPES, MAX_FILE_SIZE } from "@/types";

function Row({ label, desc, children }: { label: string; desc?: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-3 border-b border-line py-4 last:border-0 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <p className="text-sm font-medium text-slate-100">{label}</p>
        {desc && <p className="mt-0.5 text-xs text-faint">{desc}</p>}
      </div>
      <div className="shrink-0">{children}</div>
    </div>
  );
}

export default function SettingsPage() {
  const { prefs, update } = usePreferences();
  const queryClient = useQueryClient();
  const [copied, setCopied] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [checking, setChecking] = useState(false);
  const [health, setHealth] = useState<string | null>(null);

  const flash = (msg: string) => { setNotice(msg); setTimeout(() => setNotice(null), 3000); };

  const checkBackend = async () => {
    setChecking(true); setHealth(null);
    const started = performance.now();
    try {
      const res = await fetch(`${API_BASE_URL}/api/v1/stats`, { signal: AbortSignal.timeout(5000) });
      const ms = Math.round(performance.now() - started);
      setHealth(res.ok ? `Terhubung — HTTP ${res.status} dalam ${ms} ms.` : `Backend merespons HTTP ${res.status} (${ms} ms).`);
    } catch {
      setHealth("Tidak dapat terhubung. Pastikan backend Go berjalan di alamat di atas.");
    } finally { setChecking(false); }
  };

  return (
    <div>
      <PageHeader title="Settings" desc="Konfigurasi koneksi backend dan preferensi workspace. Preferensi tersimpan lokal di browser ini." />
      {notice && <p role="status" className="mb-4 rounded-xl border border-emerald-500/25 bg-emerald-500/[0.07] px-4 py-2.5 text-sm text-emerald-200">{notice}</p>}

      <div className="grid gap-4 sm:gap-5 xl:grid-cols-2">
        <Card className="p-4 sm:p-5">
          <h2 className="mb-2 flex items-center gap-2 font-semibold text-white"><Server size={17} className="text-violet-300" /> Backend</h2>
          <Row label="API Base URL" desc="Diatur lewat env NEXT_PUBLIC_API_BASE_URL saat build/dev.">
            <div className="flex items-center gap-2">
              <code className="max-w-[220px] truncate rounded-lg border border-line bg-ink/60 px-3 py-2 font-mono text-xs text-cyan-200">{API_BASE_URL}</code>
              <Button variant="outline" aria-label="Salin API base URL" onClick={async () => { if (await copyText(API_BASE_URL)) { setCopied(true); setTimeout(() => setCopied(false), 2000); } }}>
                {copied ? <Check size={15} className="text-emerald-400" /> : <Copy size={15} />}
              </Button>
            </div>
          </Row>
          <Row label="Status koneksi" desc={health ?? "Uji koneksi ke endpoint /api/v1/stats."}>
            <Button variant="outline" disabled={checking} onClick={checkBackend}>{checking ? "Mengecek…" : "Test Connection"}</Button>
          </Row>
          <Row label="Batas ukuran upload" desc="Validasi di frontend; batas final ditegakkan backend.">
            <span className="inline-flex items-center gap-2 text-sm font-medium text-white"><HardDrive size={15} className="text-faint" /> {formatBytes(MAX_FILE_SIZE)} / file</span>
          </Row>
          <Row label="Ekstensi yang diterima">
            <span className="font-mono text-xs text-muted">{ACCEPTED_EXTENSIONS.join("  ").toUpperCase()}</span>
          </Row>
        </Card>

        <Card className="p-4 sm:p-5">
          <h2 className="mb-2 flex items-center gap-2 font-semibold text-white"><SlidersHorizontal size={17} className="text-violet-300" /> Preferensi Lokal</h2>
          <Row label="Baris per halaman" desc="Dipakai tabel Classes, Methods, Fields, dan Offsets.">
            <Select value={prefs.pageSize} onChange={(e) => { update({ pageSize: Number(e.target.value) }); flash("Preferensi tersimpan."); }} aria-label="Baris per halaman">
              {[10, 25, 50, 100].map((n) => <option key={n} value={n}>{n} baris</option>)}
            </Select>
          </Row>
          <Row label="Tipe analisis default" desc="Terpilih otomatis di halaman New Analysis.">
            <Select value={prefs.defaultAnalysisType} onChange={(e) => { update({ defaultAnalysisType: e.target.value }); flash("Preferensi tersimpan."); }} aria-label="Tipe analisis default">
              {ANALYSIS_TYPES.map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
            </Select>
          </Row>
          <Row label="Sidebar" desc="Keadaan ciut sidebar di desktop.">
            <Button variant="outline" onClick={() => { update({ sidebarCollapsed: !prefs.sidebarCollapsed }); flash("Preferensi tersimpan."); }}>
              {prefs.sidebarCollapsed ? "Perluas Sidebar" : "Ciutkan Sidebar"}
            </Button>
          </Row>
          <Row label="Word wrap Raw Output" desc="Pembungkusan baris di editor Monaco.">
            <Button variant="outline" aria-pressed={prefs.rawWordWrap} onClick={() => { update({ rawWordWrap: !prefs.rawWordWrap }); flash("Preferensi tersimpan."); }}>
              {prefs.rawWordWrap ? "Nonaktifkan" : "Aktifkan"}
            </Button>
          </Row>
        </Card>

        <Card className="p-4 sm:p-5 xl:col-span-2">
          <h2 className="mb-2 flex items-center gap-2 font-semibold text-white"><Database size={17} className="text-violet-300" /> Data Lokal</h2>
          <Row label="Cache data API" desc="Hapus cache React Query agar data dimuat ulang dari backend.">
            <Button variant="outline" onClick={() => { queryClient.clear(); flash("Cache API dibersihkan."); }}>
              <Trash2 size={15} /> Bersihkan Cache
            </Button>
          </Row>
          <Row label="Reset preferensi" desc="Kembalikan semua preferensi lokal ke nilai default.">
            <Button variant="danger" onClick={() => { clearPreferences(); update({ ...DEFAULT_PREFERENCES }); flash("Preferensi direset ke default."); }}>
              <RotateCcw size={15} /> Reset Preferensi
            </Button>
          </Row>
        </Card>
      </div>
    </div>
  );
}

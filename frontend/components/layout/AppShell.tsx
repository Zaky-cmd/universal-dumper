"use client";
import { Menu, Plus, Server } from "lucide-react";
import Link from "next/link";
import { useEffect, useState, type ReactNode } from "react";
import Sidebar from "./Sidebar";
import { usePreferences } from "@/hooks";
import { API_BASE_URL } from "@/services/api";
import { cn } from "@/lib/utils";

export default function AppShell({ children }: { children: ReactNode }) {
  const { prefs, update } = usePreferences();
  const [mobileOpen, setMobileOpen] = useState(false);
  const [online, setOnline] = useState<boolean | null>(null);

  useEffect(() => {
    let alive = true;
    const check = async () => {
      try { const r = await fetch(`${API_BASE_URL}/api/v1/stats`, { signal: AbortSignal.timeout(4000) }); if (alive) setOnline(r.ok); }
      catch { if (alive) setOnline(false); }
    };
    check();
    const t = setInterval(check, 30000);
    return () => { alive = false; clearInterval(t); };
  }, []);

  return (
    <div className="min-h-screen bg-ink text-slate-100">
      <div aria-hidden className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="absolute -top-40 left-1/3 h-96 w-96 rounded-full bg-violet-600/10 blur-[120px]" />
        <div className="absolute bottom-0 right-0 h-80 w-80 rounded-full bg-blue-600/[0.07] blur-[120px]" />
      </div>
      <Sidebar collapsed={prefs.sidebarCollapsed} onToggle={() => update({ sidebarCollapsed: !prefs.sidebarCollapsed })}
        mobileOpen={mobileOpen} onCloseMobile={() => setMobileOpen(false)} />
      <div className={cn("relative transition-[padding] duration-300", prefs.sidebarCollapsed ? "lg:pl-[76px]" : "lg:pl-[260px]")}>
        <header className="sticky top-0 z-30 flex min-h-[60px] items-center gap-3 border-b border-line bg-ink/80 px-4 backdrop-blur-md sm:px-6">
          <button onClick={() => setMobileOpen(true)} aria-label="Buka menu" className="rounded-lg p-2 text-muted hover:bg-white/5 hover:text-white lg:hidden"><Menu size={20} /></button>
          <span className="hidden items-center gap-2 rounded-full border border-line bg-white/[0.03] px-3 py-1.5 text-xs text-muted sm:inline-flex">
            <Server size={13} />
            <span className={cn("h-2 w-2 rounded-full", online === null ? "bg-zinc-500" : online ? "bg-emerald-400" : "bg-red-400")} />
            {online === null ? "Mengecek backend…" : online ? "Backend terhubung" : "Backend tidak terjangkau"}
            <span className="hidden font-mono text-faint md:inline">{API_BASE_URL}</span>
          </span>
          <Link href="/analysis/new" className="ml-auto inline-flex min-h-[40px] items-center gap-2 rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-4 py-2 text-sm font-medium text-white shadow-glow transition hover:from-violet-500 hover:to-blue-500">
            <Plus size={16} /> <span className="hidden sm:inline">New Analysis</span><span className="sm:hidden">Baru</span>
          </Link>
        </header>
        <main className="mx-auto w-full max-w-[1440px] px-4 py-6 sm:px-6 sm:py-8">{children}</main>
      </div>
    </div>
  );
}

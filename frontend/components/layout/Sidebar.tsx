"use client";
import { AnimatePresence, motion } from "framer-motion";
import { Binary, Boxes, ChevronLeft, ChevronRight, FileSearch, History, LayoutDashboard, PlusCircle, Settings, ShieldCheck, X } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";

const NAV = [
  { href: "/", label: "Overview", icon: LayoutDashboard },
  { href: "/analysis/new", label: "New Analysis", icon: PlusCircle },
  { href: "/unity", label: "Unity Dumper", icon: Boxes },
  { href: "/non-unity", label: "Non-Unity Dumper", icon: Binary },
  { href: "/protection", label: "Protection Analyzer", icon: ShieldCheck },
  { href: "/history", label: "Dump History", icon: History },
  { href: "/settings", label: "Settings", icon: Settings },
];

function isActive(pathname: string, href: string) {
  if (href === "/") return pathname === "/";
  if (href === "/analysis/new") return pathname === "/analysis/new";
  return pathname === href || pathname.startsWith(`${href}/`);
}

export default function Sidebar({ collapsed, onToggle, mobileOpen, onCloseMobile }: {
  collapsed: boolean; onToggle: () => void; mobileOpen: boolean; onCloseMobile: () => void;
}) {
  const pathname = usePathname();
  const content = (isMobile: boolean) => (
    <div className="flex h-full flex-col">
      <div className={cn("flex items-center gap-3 px-4 py-5", collapsed && !isMobile && "justify-center px-2")}>
        <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-violet-600 to-blue-600 text-white shadow-glow"><FileSearch size={20} /></span>
        {(!collapsed || isMobile) && (
          <div className="min-w-0">
            <p className="truncate font-bold tracking-tight text-white">Universal Dumper</p>
            <p className="truncate text-xs text-faint">Reverse Engineering Workspace</p>
          </div>
        )}
        {isMobile && <button onClick={onCloseMobile} aria-label="Tutup menu" className="ml-auto rounded-lg p-2 text-muted hover:bg-white/5 hover:text-white"><X size={18} /></button>}
      </div>
      <nav aria-label="Navigasi utama" className="flex-1 space-y-1 overflow-y-auto px-3 pb-4">
        {NAV.map(({ href, label, icon: Icon }) => {
          const active = isActive(pathname, href);
          return (
            <Link key={href} href={href} onClick={onCloseMobile} title={collapsed && !isMobile ? label : undefined}
              className={cn("group relative flex min-h-[44px] items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-violet-500",
                active ? "bg-gradient-to-r from-violet-600/25 to-blue-600/10 text-white" : "text-muted hover:bg-white/[0.04] hover:text-slate-100",
                collapsed && !isMobile && "justify-center px-2")}>
              {active && <span className="absolute left-0 top-1/2 h-6 w-[3px] -translate-y-1/2 rounded-full bg-gradient-to-b from-violet-400 to-blue-500" />}
              <Icon size={19} className={cn("shrink-0", active ? "text-violet-300" : "text-faint group-hover:text-slate-300")} />
              {(!collapsed || isMobile) && <span className="truncate">{label}</span>}
            </Link>
          );
        })}
      </nav>
      {!isMobile && (
        <div className="border-t border-line p-3">
          <button onClick={onToggle} aria-label={collapsed ? "Perluas sidebar" : "Ciutkan sidebar"}
            className={cn("flex min-h-[40px] w-full items-center gap-2 rounded-xl px-3 text-sm text-muted transition hover:bg-white/[0.04] hover:text-white", collapsed && "justify-center px-2")}>
            {collapsed ? <ChevronRight size={18} /> : <><ChevronLeft size={18} /> Ciutkan</>}
          </button>
        </div>
      )}
    </div>
  );

  return (
    <>
      <aside className={cn("fixed inset-y-0 left-0 z-40 hidden border-r border-line bg-[#0B0C12]/95 backdrop-blur transition-[width] duration-300 lg:block", collapsed ? "w-[76px]" : "w-[260px]")}>
        {content(false)}
      </aside>
      <AnimatePresence>
        {mobileOpen && (
          <>
            <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} onClick={onCloseMobile} className="fixed inset-0 z-40 bg-black/60 backdrop-blur-sm lg:hidden" />
            <motion.aside initial={{ x: -280 }} animate={{ x: 0 }} exit={{ x: -280 }} transition={{ type: "spring", damping: 30, stiffness: 300 }}
              className="fixed inset-y-0 left-0 z-50 w-[272px] border-r border-line bg-[#0B0C12] lg:hidden">
              {content(true)}
            </motion.aside>
          </>
        )}
      </AnimatePresence>
    </>
  );
}

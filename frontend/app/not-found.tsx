import Link from "next/link";
import { FileQuestion } from "lucide-react";

export default function NotFound() {
  return (
    <div className="flex flex-col items-center gap-3 py-24 text-center">
      <span className="flex h-14 w-14 items-center justify-center rounded-2xl border border-line bg-white/[0.04] text-faint"><FileQuestion size={26} /></span>
      <h1 className="text-xl font-bold text-white">Halaman tidak ditemukan</h1>
      <p className="text-sm text-muted">Rute yang kamu tuju tidak ada di workspace ini.</p>
      <Link href="/" className="mt-2 inline-flex min-h-[40px] items-center rounded-xl bg-gradient-to-r from-violet-600 to-blue-600 px-4 py-2 text-sm font-medium text-white">Kembali ke Overview</Link>
    </div>
  );
}

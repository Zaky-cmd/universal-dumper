"use client";
import { useEffect, useRef, useState } from "react";
import { loadPreferences, savePreferences, type Preferences } from "@/lib/preferences";
import { api } from "@/services/api";
import type { ProgressEvent } from "@/types";

export function useDebounce<T>(value: T, delay = 350): T {
  const [v, setV] = useState(value);
  useEffect(() => { const t = setTimeout(() => setV(value), delay); return () => clearTimeout(t); }, [value, delay]);
  return v;
}

export function usePreferences() {
  const [prefs, setPrefs] = useState<Preferences>(() => loadPreferences());
  useEffect(() => {
    const on = (e: Event) => setPrefs((e as CustomEvent<Preferences>).detail);
    window.addEventListener("ud:preferences", on);
    return () => window.removeEventListener("ud:preferences", on);
  }, []);
  const update = (patch: Partial<Preferences>) => { const next = { ...prefs, ...patch }; setPrefs(next); savePreferences(next); };
  return { prefs, update };
}

/** SSE progress untuk satu job; berhenti saat status terminal. */
export function useJobProgress(id: string | null, enabled: boolean) {
  const [event, setEvent] = useState<ProgressEvent | null>(null);
  const [error, setError] = useState<string | null>(null);
  const doneRef = useRef(false);
  useEffect(() => {
    if (!id || !enabled) return;
    doneRef.current = false;
    const es = new EventSource(api.progressUrl(id));
    es.onmessage = (msg) => {
      try {
        const data = JSON.parse(msg.data) as ProgressEvent;
        setEvent(data); setError(null);
        if (["completed", "failed", "cancelled"].includes(data.status)) { doneRef.current = true; es.close(); }
      } catch { /* abaikan frame non-JSON */ }
    };
    es.onerror = () => { if (!doneRef.current) setError("Koneksi progress terputus, mencoba menyambung ulang…"); };
    return () => es.close();
  }, [id, enabled]);
  return { event, error };
}

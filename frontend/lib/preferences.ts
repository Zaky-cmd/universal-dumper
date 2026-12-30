export interface Preferences { pageSize: number; defaultAnalysisType: string; sidebarCollapsed: boolean; rawWordWrap: boolean }
export const DEFAULT_PREFERENCES: Preferences = { pageSize: 25, defaultAnalysisType: "auto", sidebarCollapsed: false, rawWordWrap: true };
const KEY = "universal-dumper:preferences";
export function loadPreferences(): Preferences {
  if (typeof window === "undefined") return DEFAULT_PREFERENCES;
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...DEFAULT_PREFERENCES, ...(JSON.parse(raw) as Partial<Preferences>) } : DEFAULT_PREFERENCES;
  } catch { return DEFAULT_PREFERENCES; }
}
export function savePreferences(p: Preferences) {
  try { localStorage.setItem(KEY, JSON.stringify(p)); } catch { /* abaikan */ }
  window.dispatchEvent(new CustomEvent("ud:preferences", { detail: p }));
}
export function clearPreferences() { try { localStorage.removeItem(KEY); } catch { /* abaikan */ } }

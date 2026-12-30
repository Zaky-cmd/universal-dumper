export type AnalysisType = "auto" | "unity-il2cpp" | "unity-mono" | "non-unity" | "protection";
export type JobStatus = "queued" | "uploading" | "running" | "completed" | "failed" | "cancelled" | string;

export interface JobSummary {
  id: string;
  fileName: string;
  fileSize: number;
  analysisType: string;
  engine: string;
  status: JobStatus;
  progress: number;
  classCount: number;
  methodCount: number;
  createdAt: string;
  durationMs: number;
}

export interface DetectionItem { label?: string; name?: string; value?: string; detail?: string; confidence?: number; [k: string]: unknown }

export interface JobSummaryDetail {
  applicationName: string;
  packageName: string;
  engine: string;
  architecture: string;
  binaryFormat: string;
  sectionCount: number;
  symbolCount: number;
  stringCount: number;
  classCount: number;
  methodCount: number;
  fieldCount: number;
  detectionReport: DetectionItem[] | string[];
}

export interface JobDetail {
  id: string;
  fileName: string;
  fileSize: number;
  analysisType: string;
  status: JobStatus;
  progress: number;
  stage: string;
  createdAt: string;
  durationMs: number;
  error: string;
  summary: JobSummaryDetail;
}

export interface Paged<T> { items: T[]; total: number; page: number; pageSize: number }
export interface ClassItem { name: string; namespace: string; fieldCount: number; methodCount: number }
export interface MethodItem { name: string; className: string; namespace: string; returnType: string; parameters: string; offset: string; rva: string }
export interface FieldItem { name: string; className: string; type: string; offset: string }
export interface OffsetItem { symbol: string; className: string; methodName: string; offset: string; rva: string; address: string }
export interface ProtectionItem { type: string; status: string; evidence: string; confidence: number; recommendation: string }
export interface ActivityPoint { date: string; count: number }
export interface Stats { totalAnalyses: number; successful: number; failed: number; totalClasses: number; totalMethods: number; activity: ActivityPoint[]; recent: JobSummary[] }
export interface ProgressEvent { progress: number; stage: string; status: JobStatus }
export type ExportFormat = "txt" | "json" | "csv" | "hpp";
export type ExportScope = "complete" | "classes" | "methods" | "fields" | "offsets";
export type ResultTab = "summary" | "classes" | "methods" | "fields" | "offsets" | "protection" | "raw";

export const ANALYSIS_TYPES: { value: AnalysisType; label: string; desc: string }[] = [
  { value: "auto", label: "Auto Detect", desc: "Deteksi engine & format binary secara otomatis" },
  { value: "unity-il2cpp", label: "Unity IL2CPP", desc: "Dump class, method, field & offset dari libil2cpp" },
  { value: "unity-mono", label: "Unity Mono", desc: "Analisis assembly Mono / managed DLL" },
  { value: "non-unity", label: "Non-Unity", desc: "ELF, PE, DEX & binary native umum" },
  { value: "protection", label: "Protection Analyzer", desc: "Deteksi packer, anti-debug, obfuscation & proteksi" },
];

export const ACCEPTED_EXTENSIONS = [".apk", ".so", ".elf", ".dex", ".dll", ".exe", ".dat"] as const;
export const MAX_FILE_SIZE = 512 * 1024 * 1024; // 512 MB (info UI; batas final di backend)

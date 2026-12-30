"use client";
import { ShieldCheck } from "lucide-react";
import TypeLanding from "@/components/analysis/TypeLanding";

export default function ProtectionPage() {
  return (
    <TypeLanding
      title="Protection Analyzer"
      desc="Deteksi mekanisme proteksi binary beserta bukti, tingkat keyakinan, dan rekomendasi penanganannya."
      icon={ShieldCheck}
      uploadType="protection"
      filter={(j) => /protection/i.test(j.analysisType)}
      features={[
        "Packer & obfuscation detection",
        "Anti-debug dan anti-tamper checks",
        "Root / emulator detection indicators",
        "Evidence, confidence, dan rekomendasi per temuan",
      ]}
    />
  );
}

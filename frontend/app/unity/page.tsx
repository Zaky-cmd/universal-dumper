"use client";
import { Boxes } from "lucide-react";
import TypeLanding from "@/components/analysis/TypeLanding";

export default function UnityPage() {
  return (
    <TypeLanding
      title="Unity Dumper"
      desc="Dump struktur Unity IL2CPP dan Mono: class, method, field, dan offset siap pakai untuk riset dan modding."
      icon={Boxes}
      uploadType="unity-il2cpp"
      filter={(j) => /unity|il2cpp|mono/i.test(`${j.engine} ${j.analysisType}`)}
      features={[
        "Unity IL2CPP: metadata & libil2cpp.so",
        "Unity Mono: assembly managed DLL",
        "Offset, RVA, dan alamat method",
        "Export TXT, JSON, CSV, dan header C++ (.hpp)",
      ]}
    />
  );
}

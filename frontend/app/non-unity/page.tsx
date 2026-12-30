"use client";
import { Binary } from "lucide-react";
import TypeLanding from "@/components/analysis/TypeLanding";

export default function NonUnityPage() {
  return (
    <TypeLanding
      title="Non-Unity Dumper"
      desc="Analisis binary native dan managed di luar Unity: ELF, PE (EXE/DLL), DEX, dan format DAT."
      icon={Binary}
      uploadType="non-unity"
      filter={(j) => /non-unity/i.test(j.analysisType) || (!/unity|il2cpp|mono/i.test(`${j.engine} ${j.analysisType}`) && !/protection/i.test(j.analysisType))}
      features={[
        "ELF & SO untuk Android/Linux native",
        "PE EXE/DLL untuk Windows",
        "DEX untuk aplikasi Android",
        "Section, symbol, string, dan arsitektur",
      ]}
    />
  );
}

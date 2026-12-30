import type { Metadata, Viewport } from "next";
import type { ReactNode } from "react";
import AppShell from "@/components/layout/AppShell";
import Providers from "@/components/layout/Providers";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "Universal Dumper", template: "%s · Universal Dumper" },
  description: "Dark reverse engineering workspace untuk dump Unity IL2CPP/Mono, binary non-Unity, dan analisis proteksi.",
};
export const viewport: Viewport = { themeColor: "#08090D", width: "device-width", initialScale: 1 };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="id">
      <body>
        <Providers>
          <AppShell>{children}</AppShell>
        </Providers>
      </body>
    </html>
  );
}

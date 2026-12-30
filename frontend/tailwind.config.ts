import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#08090D",
        surface: { DEFAULT: "#101218", raised: "#151822", overlay: "#1A1E2B" },
        line: "rgba(255,255,255,0.08)",
        muted: "#9AA3B2",
        faint: "#6B7280",
        accent: { DEFAULT: "#8B5CF6", blue: "#3B82F6", cyan: "#22D3EE" },
      },
      fontFamily: {
        sans: ["Inter", "system-ui", "-apple-system", "Segoe UI", "Roboto", "sans-serif"],
        mono: ["JetBrains Mono", "ui-monospace", "SFMono-Regular", "Menlo", "monospace"],
      },
      boxShadow: {
        glow: "0 0 0 1px rgba(139,92,246,.25), 0 8px 32px -12px rgba(139,92,246,.45)",
        card: "0 10px 30px -18px rgba(0,0,0,.8)",
      },
      keyframes: {
        shimmer: { "0%": { backgroundPosition: "-400px 0" }, "100%": { backgroundPosition: "400px 0" } },
        pulseDot: { "0%,100%": { opacity: "1" }, "50%": { opacity: ".35" } },
      },
      animation: { shimmer: "shimmer 1.6s linear infinite", pulseDot: "pulseDot 1.6s ease-in-out infinite" },
    },
  },
  plugins: [],
};
export default config;

import { useId, useMemo } from "react";
import { brandQrShape } from "@/lib/brandQr";

// Verdes do logótipo, escurecidos: a câmara clareia-os ao apontar para um ecrã.
const INK = "#0B2B24";
const GREEN = "#0F4334";
const PAPER = "#F4F8F5";
const QUIET = 4;

// QR do Bindnet: módulos arredondados em verde-escuro e o símbolo ao
// centro. Sempre escuro sobre claro, também no tema escuro, para se ler bem.
export function BrandQr({ value, label }: { value: string; label: string }) {
  const gradient = useId();
  const { size, modules, eyes, hole } = useMemo(() => brandQrShape(value), [value]);
  const box = size + QUIET * 2;
  const logo = hole - 1;
  return (
    <svg viewBox={`${-QUIET} ${-QUIET} ${box} ${box}`} role="img" aria-label={label} className="w-full max-w-96 rounded-xl border" style={{ background: PAPER }}>
      <defs>
        <linearGradient id={gradient} gradientUnits="userSpaceOnUse" x1={0} y1={0} x2={size} y2={size}>
          <stop offset="0" stopColor={GREEN} />
          <stop offset="1" stopColor={INK} />
        </linearGradient>
      </defs>
      <path d={modules} fill={`url(#${gradient})`} />
      {eyes.map(([x, y]) => (
        <g key={`${x}-${y}`}>
          <rect x={x + 0.5} y={y + 0.5} width={6} height={6} rx={1.7} fill="none" stroke={INK} strokeWidth={1} />
          <rect x={x + 2} y={y + 2} width={3} height={3} rx={0.9} fill={GREEN} />
        </g>
      ))}
      <image href="/bindnet-logo.svg" x={(size - logo) / 2} y={(size - logo) / 2} width={logo} height={logo} />
    </svg>
  );
}

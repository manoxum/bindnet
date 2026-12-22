export interface Impairment {
  delayMs: number;
  jitterMs: number;
  lossPercent: number;
  rateKbit: number;
  expiresAt?: string;
}

export const IMPAIRMENT_PRESETS: { id: string; label: string; value: Impairment }[] = [
  { id: "3g", label: "3G", value: { delayMs: 100, jitterMs: 30, lossPercent: 0.5, rateKbit: 1500 } },
  { id: "edge", label: "2G/EDGE", value: { delayMs: 300, jitterMs: 100, lossPercent: 1, rateKbit: 200 } },
  { id: "bad-wifi", label: "Wi-Fi fraco", value: { delayMs: 40, jitterMs: 40, lossPercent: 5, rateKbit: 0 } },
  { id: "satellite", label: "Satélite", value: { delayMs: 600, jitterMs: 50, lossPercent: 0.5, rateKbit: 5000 } },
  { id: "lossy", label: "Perda 10%", value: { delayMs: 0, jitterMs: 0, lossPercent: 10, rateKbit: 0 } },
];

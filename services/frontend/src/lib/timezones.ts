// Fusos horários IANA oferecidos no setup e nas configurações. Usa a lista
// do próprio browser quando disponível; o backend valida o nome escolhido.
const fallback = [
  "UTC",
  "Africa/Sao_Tome",
  "Africa/Luanda",
  "Africa/Maputo",
  "Atlantic/Cape_Verde",
  "Africa/Bissau",
  "Europe/Lisbon",
  "America/Sao_Paulo",
  "Asia/Dili",
  "Asia/Macau",
];

export function timezoneOptions(): string[] {
  const intl = Intl as unknown as { supportedValuesOf?: (key: string) => string[] };
  const zones = intl.supportedValuesOf?.("timeZone") ?? [];
  return Array.from(new Set(["UTC", ...fallback, ...zones])).sort((a, b) =>
    a === "UTC" ? -1 : b === "UTC" ? 1 : a.localeCompare(b),
  );
}

export function browserTimezone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
}

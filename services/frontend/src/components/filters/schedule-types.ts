export interface ContentSchedule {
  id: string;
  name: string;
  targetType: "profile" | "device";
  targetId: string;
  planId: string;
  days: number[];
  startMinute: number;
  endMinute: number;
  enabled: boolean;
  activeNow: boolean;
}

export interface ContentScheduleRequest {
  name: string;
  targetType: "profile" | "device";
  targetId: string;
  planId: string;
  noInternet: boolean;
  days: number[];
  startMinute: number;
  endMinute: number;
  enabled: boolean;
}

export const WEEKDAYS: { value: number; short: string }[] = [
  { value: 1, short: "Seg" },
  { value: 2, short: "Ter" },
  { value: 3, short: "Qua" },
  { value: 4, short: "Qui" },
  { value: 5, short: "Sex" },
  { value: 6, short: "Sáb" },
  { value: 7, short: "Dom" },
];

export function minutesToTime(minutes: number) {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}`;
}

export function timeToMinutes(value: string) {
  const [h, m] = value.split(":").map(Number);
  return (h || 0) * 60 + (m || 0);
}

export function daysLabel(days: number[]) {
  if (days.length === 7) return "Todos os dias";
  if (days.join(",") === "1,2,3,4,5") return "Dias úteis";
  if (days.join(",") === "6,7") return "Fim de semana";
  return WEEKDAYS.filter((d) => days.includes(d.value))
    .map((d) => d.short)
    .join(", ");
}

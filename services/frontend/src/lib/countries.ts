// Bandeira (emoji de indicadores regionais) e nome de um país a partir do código
// ISO de 2 letras. Sem dependências; se o código não for válido devolve «🏳» / o código.
export function countryFlag(code?: string): string {
  const c = (code ?? "").trim().toUpperCase();
  if (!/^[A-Z]{2}$/.test(c)) return "🏳";
  return String.fromCodePoint(...[...c].map((ch) => 0x1f1e6 + ch.charCodeAt(0) - 65));
}

const names = (() => {
  try {
    return new Intl.DisplayNames(["pt"], { type: "region" });
  } catch {
    return null;
  }
})();

/** «Japão»; se o navegador não souber, o próprio código. */
export function countryName(code?: string): string {
  const c = (code ?? "").trim().toUpperCase();
  const name = /^[A-Z]{2}$/.test(c) ? names?.of(c) : undefined;
  return name && name !== c ? name : c;
}

/** «🇯🇵 JP — Japão». */
export function countryLabel(code?: string): string {
  const c = (code ?? "").trim().toUpperCase();
  if (!/^[A-Z]{2}$/.test(c)) return c || "—";
  const name = countryName(c);
  return `${countryFlag(c)} ${c}${name !== c ? ` — ${name}` : ""}`;
}

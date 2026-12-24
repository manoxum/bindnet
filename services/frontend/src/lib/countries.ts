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

const englishNames = (() => {
  try {
    return new Intl.DisplayNames(["en"], { type: "region" });
  } catch {
    return null;
  }
})();
let codeByName: Map<string, string> | undefined;

/** «united-states» / «Canada» → «US» / «CA»; vazio se não reconhecer. */
export function countryCodeByName(name?: string): string {
  if (!englishNames) return "";
  if (!codeByName) {
    codeByName = new Map();
    for (let a = 65; a <= 90; a++) {
      for (let b = 65; b <= 90; b++) {
        const code = String.fromCharCode(a, b);
        const label = englishNames.of(code);
        if (label && label !== code) codeByName.set(label.toLowerCase(), code);
      }
    }
    codeByName.set("usa", "US");
    codeByName.set("uk", "GB");
  }
  return codeByName.get((name ?? "").replace(/-/g, " ").trim().toLowerCase()) ?? "";
}

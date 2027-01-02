// Minifica o JavaScript e o CSS das páginas do programa de computador (internal/panel/static), para o programa
// os levar mais pequenos. Os originais não se tocam: escreve cópias e o overlay.json que as troca na compilação
// (go build -overlay). Ficheiro a ficheiro, com os mesmos nomes: a página pede os módulos tal como estão.
// O esbuild é o que o painel já traz (dependência do Vite), por isso não há pacote novo.
// Uso: node minify-pages.mjs <node_modules do painel> <pasta das páginas> <pasta de saída>
import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, extname, join, resolve } from "node:path";

const [modules, pages, output] = process.argv.slice(2).map((path) => resolve(path));
if (!output) throw new Error("uso: minify-pages.mjs <node_modules> <páginas> <saída>");
const { transformSync } = createRequire(import.meta.url)(join(modules, "esbuild"));

rmSync(output, { recursive: true, force: true });
const replaced = {};
let before = 0;
let after = 0;
for (const entry of readdirSync(pages, { recursive: true, withFileTypes: true })) {
  const loader = extname(entry.name).slice(1);
  if (!entry.isFile() || (loader !== "js" && loader !== "css")) continue;
  const source = join(entry.parentPath ?? entry.path, entry.name);
  const target = join(output, source.slice(pages.length));
  const text = readFileSync(source, "utf8");
  // Sem «format» nem alvo antigo: fica o mesmo módulo, com os mesmos import e export.
  const { code } = transformSync(text, { loader, minify: true, charset: "utf8", sourcefile: source });
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, code);
  replaced[source] = target;
  before += Buffer.byteLength(text);
  after += Buffer.byteLength(code);
}
if (before === 0) throw new Error(`sem páginas em ${pages}`);
writeFileSync(join(output, "overlay.json"), JSON.stringify({ Replace: replaced }));
console.log(`[minify-pages] ${Object.keys(replaced).length} ficheiros: ${before} -> ${after} bytes`);

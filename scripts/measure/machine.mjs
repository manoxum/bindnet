// Mede o Bindnet deste computador, só a ler: processador e memória de cada programa durante 30 s, e o atraso e a
// codificação da imagem que o agente já registou. Não mostra nomes, endereços nem linhas do registo.
// Uso: node scripts/measure/machine.mjs [minutos do registo, por omissão 60]
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { cpus, homedir, loadavg, platform, totalmem } from "node:os";
import { join } from "node:path";

const SECONDS = 30;
const minutes = Number(process.argv[2] ?? 60);
const OURS = /^(bindnet|backend|dns-provider|postgres|nginx|worker)/;

// Processador gasto (s) e memória (bytes) por processo.
function windowsProcesses() {
  const script = "Get-Process | Select-Object Id,Name,CPU,WS | ConvertTo-Json -Compress";
  const list = JSON.parse(execFileSync("powershell.exe", ["-NoProfile", "-Command", script], { maxBuffer: 1 << 26 }));
  return list.map((one) => ({ id: one.Id, name: one.Name, cpu: one.CPU ?? 0, memory: one.WS }));
}

function linuxProcesses() {
  const found = [];
  for (const id of readdirSync("/proc").filter((entry) => /^\d+$/.test(entry))) {
    try {
      const stat = readFileSync(`/proc/${id}/stat`, "utf8");
      const fields = stat.slice(stat.lastIndexOf(")") + 2).split(" ");
      const name = stat.slice(stat.indexOf("(") + 1, stat.lastIndexOf(")"));
      found.push({ id, name, cpu: (Number(fields[11]) + Number(fields[12])) / 100, memory: Number(fields[21]) * 4096 });
    } catch {
      // O processo acabou entretanto.
    }
  }
  return found;
}

const processes = platform() === "win32" ? windowsProcesses : linuxProcesses;
// O nome do agente traz o resumo do ficheiro: sem ele, os números de duas versões comparam-se.
const plain = (name) => name.replace(/-[0-9a-f]{12,}$/, "").replace(/-v\d.*$/, "");

async function usage() {
  const before = new Map(processes().map((one) => [one.id, one.cpu]));
  const began = Date.now();
  await new Promise((resolve) => setTimeout(resolve, SECONDS * 1000));
  const after = processes();
  const took = (Date.now() - began) / 1000;
  const total = new Map();
  let all = 0;
  for (const one of after) {
    const spent = Math.max(0, one.cpu - (before.get(one.id) ?? one.cpu));
    all += spent;
    if (!OURS.test(one.name)) continue;
    const sum = total.get(plain(one.name)) ?? { count: 0, cpu: 0, memory: 0 };
    total.set(plain(one.name), { count: sum.count + 1, cpu: sum.cpu + spent, memory: sum.memory + one.memory });
  }
  console.log(`processador de todo o computador: ${((all / took / cpus().length) * 100).toFixed(0)} %`);
  for (const [name, sum] of [...total].sort((a, b) => b[1].cpu - a[1].cpu)) {
    console.log(`${name} (${sum.count}): ${((sum.cpu / took) * 100).toFixed(1)} % de um núcleo, ${(sum.memory / 2 ** 20).toFixed(0)} MB`);
  }
}

const at = (values, part) => values.sort((a, b) => a - b)[Math.min(values.length - 1, Math.floor(values.length * part))];

function image() {
  const base = platform() === "win32" ? process.env.APPDATA : (process.env.XDG_CONFIG_HOME ?? join(homedir(), ".config"));
  const folder = process.env.BINDNET_DESKTOP_DIR ?? join(base, "bindnet-desktop");
  const files = ["agent.log.2", "agent.log.1", "agent.log"].map((name) => join(folder, name)).filter(existsSync);
  const rows = [];
  const line = /^(\d+)\/(\d+)\/(\d+) (\d+):(\d+):(\d+) ecra: (\d+) img.*atraso ([\d.]+) \/ ([\d.]+), .*?([\d.]+) \/ ([\d.]+)$/;
  for (const text of files.flatMap((file) => readFileSync(file, "utf8").split(/\r?\n/))) {
    const match = line.exec(text);
    if (!match) continue;
    const [year, month, day, hour, minute, second, frames, ...times] = match.slice(1).map(Number);
    if (Date.now() - new Date(year, month - 1, day, hour, minute, second) <= minutes * 60000) rows.push([frames, ...times]);
  }
  if (!rows.length) return console.log(`imagem: nada enviado nos últimos ${minutes} min`);
  const column = (index, part) => at(rows.map((row) => row[index]), part).toFixed(1);
  console.log(`imagem enviada (${rows.length} medidas de 5 s, ${minutes} min): ${column(0, 0.5)} img/s`);
  console.log(`  atraso: meio ${column(1, 0.5)} ms; p95 de cada medida: mediana ${column(2, 0.5)}, pior 5 % ${column(2, 0.95)}`);
  console.log(`  codificação: meio ${column(3, 0.5)} ms; p95 de cada medida: mediana ${column(4, 0.5)}, pior 5 % ${column(4, 0.95)}`);
}

console.log(`${platform()}, ${cpus().length} núcleos, ${(totalmem() / 2 ** 30).toFixed(0)} GB; carga ${loadavg()[0].toFixed(1)}`);
await usage();
image();

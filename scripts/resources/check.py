#!/usr/bin/env python3
"""Mede o Bindnet em execucao e reprova acima dos limites.

So le cgroups e /proc. Memoria: anonima + kernel + partilhada (os buffers do
PostgreSQL) dos contentores "bindnet-*", mais o PSS do programa de computador. Processador: pico, em % da
maquina inteira. Limites: BINDNET_MAX_MB (50) e BINDNET_MAX_CPU (5).
"""
import glob
import os
import subprocess
import sys
import time

PROCESSES = {
    "kxf-bindnet-desktop/kxf-bindnet-desktop": "programa (Go)",
    "bin/bindnet-remote-": "agente (Rust)",
    "bindnet-desktop/ui/main.py": "janela (Python)",
}


def containers():
    out = subprocess.run(["docker", "ps", "--no-trunc", "--format", "{{.ID}} {{.Names}}"],
                         capture_output=True, text=True, check=True).stdout
    found = {}
    for line in out.splitlines():
        ident, name = line.split()
        if name.startswith("bindnet-"):
            paths = glob.glob(f"/sys/fs/cgroup/**/docker-{ident}.scope", recursive=True)
            paths = paths or glob.glob(f"/sys/fs/cgroup/docker/{ident}")
            if paths:
                found[name] = paths[0]
    return found


def programs():
    found = {}
    for directory in glob.glob("/proc/[0-9]*"):
        try:
            with open(directory + "/cmdline", "rb") as handle:
                command = handle.read().replace(b"\0", b" ").decode(errors="replace")
        except OSError:
            continue
        for marker, name in PROCESSES.items():
            if marker in command and not command.startswith(("/bin/bash", "bash")):
                found[f"{name} {directory[6:]}"] = directory
    return found


def read(path):
    with open(path) as handle:
        return handle.read()


def container_sample(path):
    stat = dict(line.split() for line in read(path + "/memory.stat").splitlines())
    memory = (int(stat["anon"]) + int(stat["kernel"]) + int(stat.get("shmem", 0))) / 2**20
    return memory, int(read(path + "/cpu.stat").split()[1]) / 1e6


def process_sample(directory):
    rollup = read(directory + "/smaps_rollup").splitlines()[1:]
    pss = next(int(line.split()[1]) for line in rollup if line.startswith("Pss:"))
    fields = read(directory + "/stat").rsplit(")", 1)[1].split()
    return pss / 1024, (int(fields[11]) + int(fields[12])) / os.sysconf("SC_CLK_TCK")


def verdict(memory, peak, max_memory, max_cpu):
    """Devolve as razoes de reprovacao (lista vazia = aprovado)."""
    reasons = []
    if not memory:
        reasons.append("nenhum servico do Bindnet medido")
    total = sum(memory.values())
    if total > max_memory:
        reasons.append(f"memoria {total:.0f} MB acima de {max_memory:.0f} MB")
    if peak > max_cpu:
        reasons.append(f"processador {peak:.1f} % acima de {max_cpu:.1f} %")
    return reasons


def measure(seconds):
    targets = [(n, p, container_sample) for n, p in containers().items()]
    targets += [(n, p, process_sample) for n, p in programs().items()]
    last, memory, totals = {}, {}, []
    for step in range(seconds + 1):
        usage = 0.0
        for name, path, sample in targets:
            used, cpu = sample(path)
            now = time.monotonic()
            memory[name] = max(used, memory.get(name, 0))
            if name in last:
                usage += (cpu - last[name][0]) / (now - last[name][1])
            last[name] = (cpu, now)
        if step:
            totals.append(100 * usage / os.cpu_count())
        time.sleep(1)
    return memory, max(totals)


def main():
    memory, peak = measure(int(os.environ.get("BINDNET_SECONDS", "60")))
    for name, used in sorted(memory.items(), key=lambda item: -item[1]):
        print(f"{name:32s}{used:8.1f} MB")
    print(f"total {sum(memory.values()):.0f} MB; pico de processador {peak:.1f} % da maquina")
    reasons = verdict(memory, peak, float(os.environ.get("BINDNET_MAX_MB", "50")),
                      float(os.environ.get("BINDNET_MAX_CPU", "5")))
    for reason in reasons:
        print("REPROVADO:", reason)
    return 1 if reasons else 0


if __name__ == "__main__":
    sys.exit(main())

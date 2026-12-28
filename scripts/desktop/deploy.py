"""Implanta o Bindnet neste computador (make deploy), reutilizando o arranque do launcher."""

import subprocess
import sys

from local_panel import SETUP_URL
from runtime import ROOT, Runtime


def ensure_environment(root=ROOT):
    """Na primeira instalação gera as senhas; um ambiente existente nunca é alterado."""
    if any((root / name).is_file() for name in (".env.main", ".env")):
        return False
    subprocess.run([str(root / "scripts/gen-secrets.sh"), "--out", ".env.main"], cwd=root, check=True)
    return True


def report(message):
    print(f"[install] {message}", flush=True)


def main():
    try:
        created = ensure_environment()
        runtime = Runtime(report=report)
        runtime.validate()
        runtime.start()
    except (OSError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"[install] Erro: {error}", file=sys.stderr)
        return 1
    if created:
        report("Foi criado o .env.main com as senhas dos serviços.")
    report("Serviços prontos.")
    if runtime.url == SETUP_URL:
        report(f"Falta a configuração: abra {SETUP_URL} neste computador.")
    return 0


if __name__ == "__main__":
    sys.exit(main())

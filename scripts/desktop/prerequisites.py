"""Requisitos do computador antes de iniciar o checkout."""

import os
import shutil
import subprocess


def check_tools():
    if os.uname().sysname != "Linux":
        raise RuntimeError("O launcher requer Linux com sessão gráfica.")
    if os.geteuid() == 0:
        raise RuntimeError("Execute como utilizador normal, sem sudo.")
    for tool in ("docker", "xdg-open"):
        if not shutil.which(tool):
            raise RuntimeError(f"Instale {tool} antes de continuar.")
    result = subprocess.run(
        ["docker", "compose", "version"], capture_output=True, check=False,
        timeout=15,
    )
    if result.returncode:
        raise RuntimeError("Instale o plugin Docker Compose v2.")

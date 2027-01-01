#!/usr/bin/env bash
# Verifica as regras de estrutura do AGENTS.md: no maximo 150 linhas por
# ficheiro de implementacao e 10 ficheiros por pasta de dominio.
# Uso: check-structure.sh [pasta...]   (padrao: services scripts)
set -euo pipefail

MAX_LINES=150
MAX_FILES=10
CODE='\.(go|ts|tsx|js|mjs|css|rs|kt|py|sh)$'
EXCLUDED='(snx_install_linux30\.sh|/prisma/(migrations|generated)/|/gradle/|/third_party/|package-lock\.json)'

log() { echo "[check-structure] $*"; }

cd "$(git rev-parse --show-toplevel)"
[ "$#" -gt 0 ] || set -- services scripts

# Ficheiros do repositorio e de cada submodulo, com o caminho a partir da raiz.
listed() {
  git ls-files -co --exclude-standard
  git ls-files --stage | awk '$1 == "160000" { print $4 }' | while IFS= read -r module; do
    if [ -e "$module/.git" ]; then
      git -C "$module" ls-files -co --exclude-standard | sed "s|^|$module/|"
    fi
  done
}

# Inclui os ficheiros novos e ignora os apagados que ainda estao no indice.
sources() {
  local prefix
  prefix=$(printf '%s|' "${@%/}")
  listed | sort -u | grep -E "^(${prefix%|})(/|$)" | grep -E "$CODE" |
    grep -vE "$EXCLUDED" | while IFS= read -r file; do
      if [ -f "$file" ]; then printf '%s\n' "$file"; fi
    done
}

files=$(sources "$@" || true)
[ -n "$files" ] || { log "nenhum ficheiro de codigo em: $*"; exit 0; }

long=$(while IFS= read -r file; do
  lines=$(wc -l < "$file")
  if [ "$lines" -gt "$MAX_LINES" ]; then printf '%6d  %s\n' "$lines" "$file"; fi
done <<< "$files" | sort -rn)

crowded=$(sed 's|/[^/]*$||' <<< "$files" | sort | uniq -c |
  awk -v max="$MAX_FILES" '$1 > max { printf "%6d  %s\n", $1, $2 }' | sort -rn)

if [ -z "$long" ] && [ -z "$crowded" ]; then
  log "estrutura dentro das regras"
  exit 0
fi
[ -z "$long" ] || { log "ficheiros com mais de $MAX_LINES linhas:"; echo "$long"; }
[ -z "$crowded" ] || { log "pastas com mais de $MAX_FILES ficheiros:"; echo "$crowded"; }
exit 1

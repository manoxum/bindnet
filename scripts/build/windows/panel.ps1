# Etapa do windows-payload.ps1: o painel web e as paginas do programa de computador, minificados. Como no
# build_panel do Bash: sem nada mudado reutiliza-se o ultimo; com as mesmas dependencias nao se repete o «npm ci».
param([string]$app, [string]$pages)
. (Join-Path $PSScriptRoot 'common.ps1')

$source = Join-Path $root 'services\bindnet-frontend'
$panel = Join-Path $cache 'panel'

# Digest <linhas>: SHA-256 do texto.
function Digest([string[]]$lines) {
  $sha = [Security.Cryptography.SHA256]::Create()
  return [BitConverter]::ToString($sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($lines -join "`n")))
}

# FileDigest <ficheiro>: SHA-256 do conteudo (o Get-FileHash e lento para centenas de ficheiros).
function FileDigest([string]$file) {
  return [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([IO.File]::ReadAllBytes($file)))
}

function Stored([string]$file) { if (Test-Path $file) { return (Get-Content $file -Raw).Trim() } return '' }

$version = node --version
Check 'node'
$deps = Digest @($version, (FileDigest "$source\package.json"), (FileDigest "$source\package-lock.json"))
$files = Get-ChildItem $source -Force | Where-Object { $_.Name -notin 'node_modules', 'dist', '.git' } |
  ForEach-Object { if ($_.PSIsContainer) { Get-ChildItem $_.FullName -Recurse -File -Force } else { $_ } } | Sort-Object FullName
$settings = Get-ChildItem Env:VITE_* | Sort-Object Name | ForEach-Object { "$($_.Name)=$($_.Value)" }
$key = Digest (@($version) + @($settings) + @($files | ForEach-Object { $_.FullName.Substring($source.Length) + ' ' + (FileDigest $_.FullName) }))

$ready = (Test-Path "$panel\node_modules\esbuild") -and (Stored "$cache\panel.deps") -eq $deps
if ($ready -and (Test-Path "$panel\dist\index.html") -and (Stored "$cache\panel.key") -eq $key) {
  Log 'painel sem alteracoes: reutiliza-se o ja compilado'
} else {
  # Copia limpa, para nao mexer no node_modules de quem programa.
  Log 'a compilar o painel'
  Remove-Item "$cache\panel.key" -ErrorAction SilentlyContinue
  if (-not $ready) { Remove-Item -Recurse -Force $panel, "$cache\panel.deps" -ErrorAction SilentlyContinue }
  robocopy $source $panel /MIR /XD node_modules dist /NFL /NDL /NJH /NJS | Out-Null
  if ($LASTEXITCODE -ge 8) { throw 'copiar o painel falhou' }
  Push-Location $panel
  try {
    if (-not $ready) {
      npm ci --no-audit --no-fund
      Check 'npm ci'
      Set-Content "$cache\panel.deps" $deps
    }
    npm run build
    Check 'npm run build'
  } finally { Pop-Location }
  # Os mapas do codigo nao se entregam; guardam-se os das ultimas 5 compilacoes, para traduzir um erro visto no navegador.
  $maps = Join-Path $cache ('panel-maps\' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
  New-Item -ItemType Directory -Force $maps | Out-Null
  Move-Item "$panel\dist\assets\*.map" $maps
  Get-ChildItem "$cache\panel-maps" -Directory | Sort-Object Name -Descending | Select-Object -Skip 5 | Remove-Item -Recurse -Force
  Set-Content "$cache\panel.key" $key
}
Copy-Item -Recurse "$panel\dist" "$app\panel"
node 'scripts\build\minify-pages.mjs' "$panel\node_modules" 'services\bindnet-desktop\internal\panel\static' $pages
Check 'minificar as paginas do programa'

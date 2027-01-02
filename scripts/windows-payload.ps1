# Junta o que o instalador de Windows leva dentro (services/bindnet-desktop/cmd/bindnet-native):
# os servicos compilados para Windows, o painel, as migracoes, o PostgreSQL, o nginx e o runtime da
# Microsoft, das fontes oficiais e com o SHA-256 fixado. Versao em PowerShell do windows-payload.sh,
# para compilar num Windows sem Docker nem WSL. Nao mexe no stack em uso. O que mudar num, muda no outro.
# As etapas estao em build\windows e correm ao mesmo tempo; BINDNET_BUILD_SERIAL=1 corre-as uma a uma.
# Requer: Go, Rust (MSVC), .NET SDK, Node.js (npm) e tar.exe (ja vem no Windows 10/11).

. (Join-Path $PSScriptRoot 'build\windows\common.ps1')
. (Join-Path $PSScriptRoot 'build\windows\steps.ps1')

# Num Windows so se junta o pacote de Windows: os outros pedem Docker ou ferramentas de Linux.
$other = @("$env:KXF_PLATFORMS" -split ',' | Where-Object { $_ -and $_ -notlike 'windows-*' })
if ($other) { throw "neste computador so se gera windows-amd64 (pedido: $($other -join ', ')); use -p windows-amd64" }

$VERSION = (Get-Content VERSION -Raw).Trim()
$compose = Get-Content docker-compose.services.yml -Raw
if ($compose -notmatch 'BINDNET_MIN_COMPATIBLE: \$\{MIN_COMPATIBLE:-(v[0-9.]+)\}') { throw 'MIN_COMPATIBLE nao encontrado' }
$MIN_COMPATIBLE = $Matches[1]

$stage = Join-Path ([IO.Path]::GetTempPath()) ("bindnet-payload-" + [guid]::NewGuid())
$app = "$stage\app"
New-Item -ItemType Directory -Force $cache, "$app\postgres", "$app\nginx\conf", "$app\bin", "$app\desktop", "$app\templates", "$app\share" | Out-Null
$steps = @()
try {
  $plan = @(
    @('ferramentas', 'tools.ps1', @($app, "$stage\tools")),
    @('agente', 'agent.ps1', @($app)),
    @('janela', 'window.ps1', @($app, "$stage\winout")),
    @('servicos', 'services.ps1', @($app)),
    @('painel', 'panel.ps1', @($app, "$stage\pages"))
  )
  foreach ($entry in $plan) {
    $step = StartStep $entry[0] $entry[1] $entry[2]
    $steps += $step
    if ($env:BINDNET_BUILD_SERIAL -eq '1') { WaitSteps @($step) }
  }
  WaitSteps $steps

  # So agora: leva dentro o agente, a janela e as paginas minificadas.
  GoBuild 'services\bindnet-desktop' './cmd/bindnet-desktop' "$app\desktop\bindnet-desktop.exe" "-H windowsgui -s -w -X main.version=$VERSION" "$stage\pages\overlay.json"

  # Ficheiros comuns (equivalente a payload_files do Bash).
  Copy-Item 'services\bindnet-frontend\nginx.conf.template' "$app\templates\frontend.conf.template"
  Copy-Item 'services\bindnet-gateway\nginx.conf.template' "$app\templates\gateway.conf.template"
  Copy-Item 'services\bindnet-gateway\bindnet-proxy.conf' "$app\templates\"
  Copy-Item -Recurse 'services\bindnet-migration\prisma\migrations' "$app\migrations"
  if (Test-Path 'services\bindnet-backend\mobileapp\bindnet.apk') { Copy-Item -Recurse 'services\bindnet-backend\mobileapp' "$app\mobileapp" } else { Log 'aviso: sem o app Android (services/bindnet-android/release.sh)' }
  Set-Content -Encoding ascii "$app\manifest.json" ('{{"version":"{0}","minCompatible":"{1}"}}' -f $VERSION, $MIN_COMPATIBLE)

  Log 'a comprimir o pacote'
  $folder = Join-Path $root 'services\bindnet-desktop\cmd\bindnet-native\payload-windows'
  $output = Join-Path $folder 'bindnet.tar.zst'
  # Tudo o que la estiver vai dentro do programa: nem o zip das versoes anteriores pode ficar.
  Remove-Item -Force "$folder\bindnet.*" -ErrorAction SilentlyContinue
  Push-Location 'services\bindnet-desktop'
  try { $env:GOWORK = 'off'; go run ./cmd/windows-pack -folder $app -output $output; Check 'comprimir o pacote' } finally { Remove-Item Env:GOWORK; Pop-Location }
  Log ('pronto: {0:N0} bytes' -f (Get-Item $output).Length)
} finally {
  StopSteps $steps
  Remove-Item -Recurse -Force $stage -ErrorAction SilentlyContinue
}

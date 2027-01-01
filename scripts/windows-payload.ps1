# Junta o que o instalador de Windows leva dentro (services/bindnet-desktop/cmd/bindnet-native):
# os servicos compilados para Windows, o painel, as migracoes, o PostgreSQL, o nginx e o runtime da
# Microsoft, das fontes oficiais e com o SHA-256 fixado. Versao em PowerShell do windows-payload.sh,
# para compilar num Windows sem Docker nem WSL. Nao mexe no stack em uso. O que mudar num, muda no outro.
# Requer: Go, Rust (MSVC), .NET SDK, Node.js (npm), tar.exe e Expand-Archive (ja vem no Windows 10/11).

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
# O do Windows pelo caminho inteiro: num Git Bash o do Git vem primeiro e nao entende "C:".
$tar = "$env:SystemRoot\System32\tar.exe"

function Log([string]$msg) { Write-Host "[windows-payload] $msg" }

# Num Windows so se junta o pacote de Windows: os outros pedem Docker ou ferramentas de Linux.
$other = @("$env:KXF_PLATFORMS" -split ',' | Where-Object { $_ -and $_ -notlike 'windows-*' })
if ($other) { throw "neste computador so se gera windows-amd64 (pedido: $($other -join ', ')); use -p windows-amd64" }

# Um programa que falha nao para o PowerShell sozinho.
function Check([string]$what) { if ($LASTEXITCODE -ne 0) { throw "$what falhou" } }

# Fetch <ficheiro na cache> <url> <sha256>: so descarrega se o ficheiro na cache nao bater com o SHA-256.
function Fetch([string]$file, [string]$url, [string]$sha) {
  if ((Test-Path $file) -and ((Get-FileHash $file -Algorithm SHA256).Hash -eq $sha.ToUpper())) { return }
  Log "a descarregar $(Split-Path -Leaf $file)"
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile "$file.part"
  if ((Get-FileHash "$file.part" -Algorithm SHA256).Hash -ne $sha.ToUpper()) { throw "SHA-256 inesperado em $(Split-Path -Leaf $file)" }
  Move-Item -Force "$file.part" $file
}

$VERSION = (Get-Content VERSION -Raw).Trim()
$compose = Get-Content docker-compose.services.yml -Raw
if ($compose -notmatch 'BINDNET_MIN_COMPATIBLE: \$\{MIN_COMPATIBLE:-(v[0-9.]+)\}') { throw 'MIN_COMPATIBLE nao encontrado' }
$MIN_COMPATIBLE = $Matches[1]

$cache = Join-Path $env:LOCALAPPDATA 'bindnet-windows'
$stage = Join-Path ([IO.Path]::GetTempPath()) ("bindnet-payload-" + [guid]::NewGuid())
New-Item -ItemType Directory -Force $cache, "$stage\app\postgres", "$stage\app\nginx\conf", "$stage\app\bin", "$stage\app\desktop", "$stage\jar", "$stage\nginx" | Out-Null
try {
  # Mesmas fontes e SHA-256 do script em Bash.
  $PG_SHA = '8fbb986005ed7cfe486d6626a7859235a9713fadd164aff0b0a37ce1b65857d4'
  $PG_URL = 'https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-windows-amd64/16.10.0/embedded-postgres-binaries-windows-amd64-16.10.0.jar'
  $NGINX_SHA = 'db8c7a529f84c819702bd1c50926b27d961a48b4f72fc7c46b30314fc2bbfd7c'
  $NGINX_URL = 'https://nginx.org/download/nginx-1.28.0.zip'
  $VC_SHA = 'cc0ff0eb1dc3f5188ae6300faef32bf5beeba4bdd6e8e445a9184072096b713b'
  $VC_URL = 'https://aka.ms/vs/17/release/vc_redist.x64.exe'

  Fetch (Join-Path $cache 'postgres.jar') $PG_URL $PG_SHA
  Fetch (Join-Path $cache 'nginx.zip') $NGINX_URL $NGINX_SHA
  Fetch (Join-Path $cache 'vc_redist.x64.exe') $VC_URL $VC_SHA

  # Vai no pacote; BINDNET_BUNDLE_WINFSP=0 deixa-o de fora. Licenca: docs/SoT/folders.md.
  if ($env:BINDNET_BUNDLE_WINFSP -ne '0') {
    Fetch (Join-Path $cache 'winfsp.msi') 'https://github.com/winfsp/winfsp/releases/download/v2.2/winfsp-2.2.26323.msi' '36ce01f9eedbbe6842b7fb4bedc79d7d4f71983e8aceb6877b46a07b331c7e19'
  }

  Log 'a preparar o PostgreSQL e o nginx'
  # O jar e um zip: copia-se com extensao .zip para o Expand-Archive aceitar.
  Copy-Item (Join-Path $cache 'postgres.jar') "$stage\jar\pg.zip"
  Expand-Archive "$stage\jar\pg.zip" "$stage\jar\x"
  $txz = Get-ChildItem "$stage\jar\x" -Recurse -Filter *.txz | Select-Object -First 1
  & $tar -xJf $txz.FullName -C "$stage\app\postgres"
  Check 'extrair o PostgreSQL'
  # Sem uso: as bibliotecas graficas do StackBuilder, que nada importa, e as traducoes das mensagens
  # (a base cria-se com --no-locale, que as fixa em ingles).
  Remove-Item -Recurse -Force "$stage\app\postgres\share\locale", "$stage\app\postgres\bin\wx*.dll", "$stage\app\postgres\bin\testplug.dll", "$stage\app\postgres\bin\libcurl.dll", "$stage\app\postgres\bin\icuio*.dll", "$stage\app\postgres\bin\icutu*.dll"
  Expand-Archive (Join-Path $cache 'nginx.zip') "$stage\nginx"
  $nginxDir = (Get-ChildItem "$stage\nginx" -Directory | Select-Object -First 1).FullName
  Copy-Item "$nginxDir\nginx.exe" "$stage\app\nginx\"
  Copy-Item "$nginxDir\conf\mime.types" "$stage\app\nginx\conf\"
  Copy-Item (Join-Path $cache 'vc_redist.x64.exe') "$stage\app\"
  if ($env:BINDNET_BUNDLE_WINFSP -ne '0') { Copy-Item (Join-Path $cache 'winfsp.msi') "$stage\app\" }
  # O OpenSSL do nginx le este ficheiro, vazio, em vez do caminho de C:\ com que foi compilado.
  Set-Content -Encoding ascii "$stage\app\nginx\conf\openssl.cnf" '# Bindnet'

  # O adb vai dentro do programa de computador; BINDNET_BUNDLE_ADB=0 deixa-o de fora. Licenca: docs/SoT/native.md.
  if ($env:BINDNET_BUNDLE_ADB -ne '0') {
    $adb = 'platform-tools_r37.0.4-win.zip'
    Fetch (Join-Path $cache $adb) "https://dl.google.com/android/repository/$adb" '03970b47fa3fa4115287c1ed1a47226bbee4d7af467abf42b31ddcdbac02722a'
    Expand-Archive (Join-Path $cache $adb) "$stage\adb"
    New-Item -ItemType Directory -Force "$stage\app\desktop\platform-tools" | Out-Null
    $from = "$stage\adb\platform-tools"
    Copy-Item "$from\adb.exe", "$from\*.dll", "$from\NOTICE.txt", "$from\source.properties" "$stage\app\desktop\platform-tools\"
  }

  function GoBuild([string]$module, [string]$pkg, [string]$out, [string]$ldflags = '-s -w') {
    Log "a compilar $(Split-Path -Leaf $out) (windows-amd64)"
    Push-Location $module
    try {
      $env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'; $env:GOWORK = 'off'
      go build -trimpath -ldflags $ldflags -o $out $pkg
      Check "go build de $pkg"
    } finally {
      Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED, Env:GOWORK -ErrorAction SilentlyContinue
      Pop-Location
    }
  }
  GoBuild 'services\bindnet-backend' './cmd/backend' "$stage\app\bin\backend.exe"
  GoBuild 'services\bindnet-worker\dns' './cmd/dns-provider' "$stage\app\bin\dns-provider.exe"

  Log 'a compilar o agente de controle remoto (Rust, MSVC)'
  Push-Location 'services\bindnet-remote'
  try { cargo build --release --locked --target x86_64-pc-windows-msvc; Check 'cargo build' } finally { Pop-Location }
  $agentDir = 'services\bindnet-desktop\internal\remote\binaries\bin\windows'
  New-Item -ItemType Directory -Force $agentDir | Out-Null
  Copy-Item 'services\bindnet-remote\target\x86_64-pc-windows-msvc\release\bindnet-remote.exe' (Join-Path $agentDir 'bindnet-remote-amd64.exe') -Force
  # O ajudante dos ecrãs de UAC (desligado até «bindnet-uac enable»).
  Push-Location 'services\bindnet-remote'
  try { cargo build --release --locked --target x86_64-pc-windows-msvc -p bindnet-uac; Check 'cargo build bindnet-uac' } finally { Pop-Location }
  Copy-Item 'services\bindnet-remote\target\x86_64-pc-windows-msvc\release\bindnet-uac.exe' "$stage\app\bin\" -Force

  Log 'a compilar a janela do Windows (WPF, .NET Framework 4.8)'
  $winDir = 'services\bindnet-desktop\internal\window\bin\windows'
  New-Item -ItemType Directory -Force $winDir | Out-Null
  dotnet build 'services\bindnet-desktop\native-window\windows\BindnetWindow.csproj' -c Release -o "$stage\winout"
  Check 'dotnet build'
  Copy-Item "$stage\winout\bindnet-window.exe" (Join-Path $winDir 'bindnet-window.exe') -Force

  Log 'a compilar o programa de computador (icone e janela)'
  GoBuild 'services\bindnet-desktop' './cmd/bindnet-desktop' "$stage\app\desktop\bindnet-desktop.exe" "-H windowsgui -s -w -X main.version=$VERSION"
  # A janela da instalacao e a mesma do painel, noutro modo.
  Copy-Item (Join-Path $winDir 'bindnet-window.exe') "$stage\app\setup-window.exe"

  # Painel: copia limpa, para nao mexer no node_modules de quem programa.
  Log 'a compilar o painel'
  $panel = Join-Path $cache 'panel'
  Remove-Item -Recurse -Force $panel -ErrorAction SilentlyContinue
  robocopy 'services\bindnet-frontend' $panel /MIR /XD node_modules dist /NFL /NDL /NJH /NJS | Out-Null
  Push-Location $panel
  try { npm ci --no-audit --no-fund; Check 'npm ci'; npm run build; Check 'npm run build' } finally { Pop-Location }

  # Ficheiros comuns (equivalente a payload_files do Bash).
  Copy-Item -Recurse "$panel\dist" "$stage\app\panel"
  New-Item -ItemType Directory -Force "$stage\app\templates", "$stage\app\share" | Out-Null
  Copy-Item 'services\bindnet-frontend\nginx.conf.template' "$stage\app\templates\frontend.conf.template"
  Copy-Item 'services\bindnet-gateway\nginx.conf.template' "$stage\app\templates\gateway.conf.template"
  Copy-Item 'services\bindnet-gateway\bindnet-proxy.conf' "$stage\app\templates\"
  Copy-Item -Recurse 'services\bindnet-migration\prisma\migrations' "$stage\app\migrations"
  try { Invoke-WebRequest -UseBasicParsing -Uri 'https://standards-oui.ieee.org/oui/oui.csv' -OutFile "$stage\app\share\oui.csv" } catch { Log 'aviso: sem a lista de fabricantes (oui.csv)' }
  if (Test-Path 'services\bindnet-backend\mobileapp\bindnet.apk') { Copy-Item -Recurse 'services\bindnet-backend\mobileapp' "$stage\app\mobileapp" } else { Log 'aviso: sem o app Android (services/bindnet-android/release.sh)' }
  Set-Content -Encoding ascii "$stage\app\manifest.json" ('{{"version":"{0}","minCompatible":"{1}"}}' -f $VERSION, $MIN_COMPATIBLE)

  $output = Join-Path $root 'services\bindnet-desktop\cmd\bindnet-native\payload-windows\bindnet.zip'
  Remove-Item -Force $output -ErrorAction SilentlyContinue
  # O tar do Windows escreve os caminhos com "/", como o zip do Bash; o Compress-Archive nem sempre.
  $top = Get-ChildItem -Name "$stage\app"
  & $tar -a -cf $output -C "$stage\app" $top
  Check 'compactar o pacote'
  Log ('pronto: {0:N0} bytes' -f (Get-Item $output).Length)
} finally {
  Remove-Item -Recurse -Force $stage -ErrorAction SilentlyContinue
}

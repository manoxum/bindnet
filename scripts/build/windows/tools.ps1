# Etapa do windows-payload.ps1: PostgreSQL, nginx, runtime da Microsoft, WinFsp e adb, das fontes oficiais e com
# o SHA-256 fixado. As mesmas fontes do windows-payload.sh.
param([string]$app, [string]$work)
. (Join-Path $PSScriptRoot 'common.ps1')
. (Join-Path $PSScriptRoot 'downloads.ps1')

$PG_SHA = '8fbb986005ed7cfe486d6626a7859235a9713fadd164aff0b0a37ce1b65857d4'
$PG_URL = 'https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-windows-amd64/16.10.0/embedded-postgres-binaries-windows-amd64-16.10.0.jar'
$NGINX_SHA = 'db8c7a529f84c819702bd1c50926b27d961a48b4f72fc7c46b30314fc2bbfd7c'
$NGINX_URL = 'https://nginx.org/download/nginx-1.28.0.zip'
$VC_SHA = 'cc0ff0eb1dc3f5188ae6300faef32bf5beeba4bdd6e8e445a9184072096b713b'
$VC_URL = 'https://aka.ms/vs/17/release/vc_redist.x64.exe'

# Unzip <zip> <pasta>: o tar do Windows le zip, e e muito mais rapido do que o Expand-Archive.
function Unzip([string]$file, [string]$to) {
  New-Item -ItemType Directory -Force $to | Out-Null
  & $tar -xf $file -C $to
  Check "extrair $(Split-Path -Leaf $file)"
}

Fetch (Join-Path $cache 'postgres.jar') $PG_URL $PG_SHA
Fetch (Join-Path $cache 'nginx.zip') $NGINX_URL $NGINX_SHA
Fetch (Join-Path $cache 'vc_redist.x64.exe') $VC_URL $VC_SHA

Log 'a preparar o PostgreSQL e o nginx'
Unzip (Join-Path $cache 'postgres.jar') "$work\jar"
$txz = Get-ChildItem "$work\jar" -Recurse -Filter *.txz | Select-Object -First 1
& $tar -xJf $txz.FullName -C "$app\postgres"
Check 'extrair o PostgreSQL'
# Sem uso: as bibliotecas graficas do StackBuilder, que nada importa, e as traducoes das mensagens
# (a base cria-se com --no-locale, que as fixa em ingles).
Remove-Item -Recurse -Force "$app\postgres\share\locale", "$app\postgres\bin\wx*.dll", "$app\postgres\bin\testplug.dll", "$app\postgres\bin\libcurl.dll", "$app\postgres\bin\icuio*.dll", "$app\postgres\bin\icutu*.dll"
# Nem as bibliotecas para compilar contra o PostgreSQL (.lib) e os modulos dos testes dele.
Remove-Item -Force "$app\postgres\lib\*.lib", "$app\postgres\lib\test_*.dll", "$app\postgres\lib\dummy_*.dll", "$app\postgres\lib\regress.dll", "$app\postgres\lib\worker_spi.dll", "$app\postgres\lib\plsample.dll", "$app\postgres\lib\delay_execution.dll"
Unzip (Join-Path $cache 'nginx.zip') "$work\nginx"
$nginxDir = (Get-ChildItem "$work\nginx" -Directory | Select-Object -First 1).FullName
Copy-Item "$nginxDir\nginx.exe" "$app\nginx\"
Copy-Item "$nginxDir\conf\mime.types" "$app\nginx\conf\"
# O OpenSSL do nginx le este ficheiro, vazio, em vez do caminho de C:\ com que foi compilado.
Set-Content -Encoding ascii "$app\nginx\conf\openssl.cnf" '# Bindnet'
# So os tres ficheiros que o PostgreSQL usa, ao lado dele: o instalador da Microsoft inteiro eram mais 25 MB.
node 'scripts\build\vc-runtime.mjs' (Join-Path $cache 'vc_redist.x64.exe') "$cache\vc-runtime"
Check 'tirar o runtime da Microsoft'
Copy-Item "$cache\vc-runtime\*.dll" "$app\postgres\bin\"

# Vai no pacote; BINDNET_BUNDLE_WINFSP=0 deixa-o de fora. Licenca: docs/SoT/folders.md.
if ($env:BINDNET_BUNDLE_WINFSP -ne '0') {
  Fetch (Join-Path $cache 'winfsp.msi') 'https://github.com/winfsp/winfsp/releases/download/v2.2/winfsp-2.2.26323.msi' '36ce01f9eedbbe6842b7fb4bedc79d7d4f71983e8aceb6877b46a07b331c7e19'
  Copy-Item (Join-Path $cache 'winfsp.msi') "$app\"
}

# O adb vai dentro do programa de computador; BINDNET_BUNDLE_ADB=0 deixa-o de fora. Licenca: docs/SoT/native.md.
if ($env:BINDNET_BUNDLE_ADB -ne '0') {
  $adb = 'platform-tools_r37.0.4-win.zip'
  Fetch (Join-Path $cache $adb) "https://dl.google.com/android/repository/$adb" '03970b47fa3fa4115287c1ed1a47226bbee4d7af467abf42b31ddcdbac02722a'
  Unzip (Join-Path $cache $adb) "$work\adb"
  New-Item -ItemType Directory -Force "$app\desktop\platform-tools" | Out-Null
  $from = "$work\adb\platform-tools"
  Copy-Item "$from\adb.exe", "$from\*.dll", "$from\NOTICE.txt", "$from\source.properties" "$app\desktop\platform-tools\"
}
VendorList "$app\share\oui.csv"

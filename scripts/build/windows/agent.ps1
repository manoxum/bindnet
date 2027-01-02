# Etapa do windows-payload.ps1: o agente de controle remoto e o ajudante dos ecras de UAC (Rust, MSVC).
param([string]$app)
. (Join-Path $PSScriptRoot 'common.ps1')

$target = 'x86_64-pc-windows-msvc'
# O runtime da Microsoft vai dentro de cada programa: o pacote ja nao o instala no Windows.
$env:CARGO_TARGET_X86_64_PC_WINDOWS_MSVC_RUSTFLAGS = '-C target-feature=+crt-static'
Push-Location 'services\bindnet-remote'
try {
  # Os dois de uma vez: a ligacao final (lto) de cada um corre ao mesmo tempo que a do outro.
  cargo build --release --locked --target $target -p bindnet-remote -p bindnet-uac
  Check 'cargo build'
} finally { Pop-Location }
$built = "services\bindnet-remote\target\$target\release"
$agentDir = 'services\bindnet-desktop\internal\remote\binaries\bin\windows'
New-Item -ItemType Directory -Force $agentDir | Out-Null
Copy-Item "$built\bindnet-remote.exe" (Join-Path $agentDir 'bindnet-remote-amd64.exe') -Force
# O ajudante dos ecras de UAC (desligado ate «bindnet-uac enable»).
Copy-Item "$built\bindnet-uac.exe" "$app\bin\" -Force

# Etapa do windows-payload.ps1: a janela do Windows (WPF, .NET Framework 4.8).
param([string]$app, [string]$out)
. (Join-Path $PSScriptRoot 'common.ps1')

$winDir = 'services\bindnet-desktop\internal\window\bin\windows'
New-Item -ItemType Directory -Force $winDir | Out-Null
# Sem servidores de compilacao a ficar na memoria depois de acabar.
dotnet build 'services\bindnet-desktop\native-window\windows\BindnetWindow.csproj' -c Release -o $out -nodeReuse:false -p:UseSharedCompilation=false
Check 'dotnet build'
Copy-Item "$out\bindnet-window.exe" (Join-Path $winDir 'bindnet-window.exe') -Force
# A janela da instalacao e a mesma do painel, noutro modo.
Copy-Item "$out\bindnet-window.exe" "$app\setup-window.exe" -Force

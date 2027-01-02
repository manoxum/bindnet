# Partes comuns as etapas do windows-payload.ps1. Le-se com «.» a partir da pasta do repositorio.

$ErrorActionPreference = 'Stop'
# Com a barra de progresso, o PowerShell 5.1 descarrega e extrai dezenas de vezes mais devagar.
$ProgressPreference = 'SilentlyContinue'
$root = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..")).Path
Set-Location $root
# O do Windows pelo caminho inteiro: num Git Bash o do Git vem primeiro e nao entende "C:".
$tar = "$env:SystemRoot\System32\tar.exe"
$cache = Join-Path $env:LOCALAPPDATA 'bindnet-windows'

function Log([string]$msg) { Write-Host "[windows-payload] $msg" }

# Um programa que falha nao para o PowerShell sozinho.
function Check([string]$what) { if ($LASTEXITCODE -ne 0) { throw "$what falhou" } }

function GoBuild([string]$module, [string]$pkg, [string]$out, [string]$ldflags = '-s -w', [string]$overlay = '') {
  Log "a compilar $(Split-Path -Leaf $out) (windows-amd64)"
  $more = @()
  if ($overlay) { $more = @('-overlay', $overlay) }
  Push-Location $module
  try {
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'; $env:GOWORK = 'off'
    go build -trimpath @more -ldflags $ldflags -o $out $pkg
    Check "go build de $pkg"
  } finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED, Env:GOWORK -ErrorAction SilentlyContinue
    Pop-Location
  }
}

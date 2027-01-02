# Etapa do windows-payload.ps1: os servicos em Go que o Windows leva.
param([string]$app)
. (Join-Path $PSScriptRoot 'common.ps1')

GoBuild 'services\bindnet-backend' './cmd/backend' "$app\bin\backend.exe"
GoBuild 'services\bindnet-worker\dns' './cmd/dns-provider' "$app\bin\dns-provider.exe"

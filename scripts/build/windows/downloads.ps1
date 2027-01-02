# O que a etapa das ferramentas descarrega para a cache. Usa o Log e o $cache do common.ps1.

# Fetch <ficheiro na cache> <url> <sha256>: so descarrega se o ficheiro na cache nao bater com o SHA-256.
function Fetch([string]$file, [string]$url, [string]$sha) {
  if ((Test-Path $file) -and ((Get-FileHash $file -Algorithm SHA256).Hash -eq $sha.ToUpper())) { return }
  Log "a descarregar $(Split-Path -Leaf $file)"
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile "$file.part"
  if ((Get-FileHash "$file.part" -Algorithm SHA256).Hash -ne $sha.ToUpper()) { throw "SHA-256 inesperado em $(Split-Path -Leaf $file)" }
  Move-Item -Force "$file.part" $file
}

# A lista de fabricantes da IEEE, guardada por 7 dias; sem rede usa-se a ultima. Pelo curl do Windows: ao
# Invoke-WebRequest o site responde 418.
function VendorList([string]$to) {
  $list = Join-Path $cache 'oui.csv'
  if (-not ((Test-Path $list) -and (Get-Item $list).Length -gt 0 -and (Get-Item $list).LastWriteTime -gt (Get-Date).AddDays(-7))) {
    # Com "Stop", o que um programa escreve em stderr podia parar o guiao.
    $ErrorActionPreference = 'Continue'
    $said = & "$env:SystemRoot\System32\curl.exe" -fsSL --retry 3 --max-time 180 -o "$list.part" https://standards-oui.ieee.org/oui/oui.csv 2>&1
    $code = $LASTEXITCODE
    $ErrorActionPreference = 'Stop'
    if ($code -eq 0) { Move-Item -Force "$list.part" $list } else {
      Remove-Item -Force "$list.part" -ErrorAction SilentlyContinue
      Log "aviso: a lista de fabricantes (oui.csv) nao se descarregou (curl $code): $said"
    }
  }
  if ((Test-Path $list) -and (Get-Item $list).Length -gt 0) { Copy-Item $list $to } else { Log 'aviso: sem a lista de fabricantes (oui.csv)' }
}

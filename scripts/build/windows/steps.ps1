# Etapas que correm ao mesmo tempo, cada uma no seu PowerShell e com o seu registo. Usa o Log do common.ps1.

# StartStep <nome> <guiao> [argumentos]: devolve a etapa em curso.
function StartStep([string]$name, [string]$file, [string[]]$arguments = @()) {
  $record = Join-Path $stage "$name.log"
  $line = @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$(Join-Path $PSScriptRoot $file)`"") + ($arguments | ForEach-Object { "`"$_`"" })
  $process = Start-Process powershell -ArgumentList $line -NoNewWindow -PassThru -RedirectStandardOutput $record -RedirectStandardError "$record.err"
  $null = $process.Handle # sem isto o PowerShell 5.1 perde o codigo de saida
  # Quem compila pode estar a projetar o ecra: a imagem passa a frente. Os programas lancados herdam-no.
  try { $process.PriorityClass = 'BelowNormal' } catch { Log "aviso: $name ficou com a prioridade normal" }
  Log "comecou: $name"
  return @{ Name = $name; Process = $process; Record = $record; Watch = [Diagnostics.Stopwatch]::StartNew() }
}

# WaitSteps <etapas>: espera por todas; se uma falhar, mostra o registo dela e para as outras.
function WaitSteps([object[]]$steps) {
  $left = [Collections.ArrayList]@($steps)
  while ($left.Count) {
    foreach ($step in @($left)) {
      if (-not $step.Process.HasExited) { continue }
      $left.Remove($step)
      if ($step.Process.ExitCode -ne 0) {
        StopSteps $left
        Get-Content $step.Record, "$($step.Record).err" -ErrorAction SilentlyContinue | ForEach-Object { Write-Host $_ }
        throw "a etapa $($step.Name) falhou"
      }
      Log ('{0}: {1:N0} s' -f $step.Name, $step.Watch.Elapsed.TotalSeconds)
      Get-Content $step.Record | Where-Object { $_ -match 'aviso:' } | ForEach-Object { Write-Host $_ }
    }
    Start-Sleep -Milliseconds 200
  }
}

# StopSteps <etapas>: para as que ainda correm, com os programas que lancaram (cargo, go, npm).
function StopSteps([object[]]$steps) {
  foreach ($step in $steps) {
    if (-not $step.Process.HasExited) { & "$env:SystemRoot\System32\taskkill.exe" /T /F /PID $step.Process.Id 2>&1 | Out-Null }
  }
}

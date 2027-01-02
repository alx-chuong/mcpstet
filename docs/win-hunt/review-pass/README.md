# Time to the first guard review prompt

## Method

Run the same probe on both revisions with Go 1.27.5 on Windows,
`GOMAXPROCS=4`, an 80 by 24 terminal and no competing build or test.
The fixed set contains one change per server for 64 distinct servers in
the HISTOR 2026-10-20 tuning half. The generator sorts by label ID,
skips unreadable pairs and pairs without new or changed tools, then
takes the first eligible change from each server. No model, server
process or browser participates.

For each pair the probe creates isolated on-disk approvals and held
changes. Each call starts at `app.guardReview` and ends at the first
terminal answer callback. The interval includes reading the stored
definitions, checking the saved state, revalidation and screen output.
Fixture creation, hashing and subsequent interaction are outside the
interval. The first call warms up the process. The result is the
arithmetic mean across servers of each server's median of five more
calls. The runner checks the first screen against the reference for
each server. All six screens within each server must match too.

## Reproduce

Get the [HISTOR data](../../../eval/README.md#get-the-data) outside
the repository. Start PowerShell 7 in a clean candidate checkout.
Use a fresh sibling directory for the control. Run outside a sandbox
that restricts Windows handles. Keep all cases, logs, identifiers and
overlays under ignored `out/demo` and share only aggregates.

```powershell
$ErrorActionPreference = 'Stop'
$env:HISTOR = (Resolve-Path '../histor-2026-10-20').Path
$candidate = $PWD.Path
$control = Join-Path (Split-Path $candidate) 'guard-review-control'
git worktree add --detach $control edb133d
if ($LASTEXITCODE) { throw 'worktree creation failed' }
$source = Join-Path $candidate 'docs/win-hunt/review-pass'
$env:PIN = Join-Path $control 'out/demo/latency'
New-Item -ItemType Directory -Path "$env:PIN/cases" -Force | Out-Null
Copy-Item "$source/headless-win.ps1" "$control/out/demo/"
Copy-Item "$source/probe.txt","$source/run.ps1","$source/make.txt" $env:PIN
Set-Location $control
$overlay = & "$control/out/demo/headless-win.ps1"
$map = Get-Content $overlay -Raw | ConvertFrom-Json -AsHashtable
$map.Replace[(Join-Path $control 'eval/pin_data_test.go')] = "$env:PIN/make.txt"
$map | ConvertTo-Json | Set-Content "$env:PIN/make.json"
Push-Location eval
go test "-overlay=$env:PIN/make.json" -run '^TestPinData$' -count=1 -timeout 25m . > "$env:PIN/make.log"
if ($LASTEXITCODE) { throw 'case preparation failed' }
Pop-Location
$runner = "$env:PIN/run.ps1"
& $runner base1
Set-Location $candidate
& $runner candidate1
Select-String '^MEAN_MS ' "$env:PIN/base1.log","$env:PIN/candidate1.log"
```

Require `64 screens OK` for both runs. Divide the control mean by the
candidate mean. For repeats use new run names so that the reference
and previous measurements remain intact.

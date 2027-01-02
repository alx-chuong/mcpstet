param([Parameter(Mandatory)][string]$Name)
$ErrorActionPreference="Stop"
$env:GOMAXPROCS=4
$env:PIN=$PSScriptRoot
$overlay=& "$PSScriptRoot/../headless-win.ps1"
if (!$overlay) {throw "no headless overlay"}
$map=Get-Content $overlay -Raw | ConvertFrom-Json -AsHashtable
$map.Replace[(Join-Path $PWD 'cmd/mcpstet/pin_latency_test.go')]="$PSScriptRoot/probe.txt"
$f="$PSScriptRoot/$Name.json"
$map | ConvertTo-Json | Set-Content $f
$log="$PSScriptRoot/$Name.log"
go test "-overlay=$f" -run '^TestPinLatency$' -timeout 25m -v -count=1 ./cmd/mcpstet 2>&1 | Tee-Object -FilePath $log | Select-Object -Last 4
if($LASTEXITCODE){Get-Content $log -First 6;throw "test failed"}
function Get-PinHashes($file) {Get-Content $file | Where-Object {$_ -match '^PIN '} | ForEach-Object {($_ -split " ")[2]}}
$hashes=@(Get-PinHashes $log)
if($hashes.Count -ne 64){throw 'wrong count'}
if($Name -ne 'base1' -and (Compare-Object (Get-PinHashes "$PSScriptRoot/base1.log") $hashes -SyncWindow 0)){throw "output mismatch"}
Write-Output "64 screens OK"

$ErrorActionPreference = "Stop"
$root = (Get-Location).Path
if (!(Test-Path -LiteralPath "$root/internal/page/browser_windows.go")) { throw "Run from worktree root" }
$out = Join-Path $PSScriptRoot (".headless/" + (Split-Path $root -Leaf))
New-Item -ItemType Directory -Force -Path $out | Out-Null
$files = @{}
function Write-HeadlessSource([string]$rel, [string]$src) {
  $file = Join-Path $out ($rel.Replace('/','-') + ".txt")
  [IO.File]::WriteAllText($file,$src)
  $files[(Join-Path $root $rel)] = $file
}
Write-HeadlessSource "internal/page/browser_windows.go" ('package page' + [Environment]::NewLine + 'func Browser(url string) error { panic("headless: browser") }')
Write-HeadlessSource "internal/guard/notify_windows.go" ('package guard' + [Environment]::NewLine + 'import ("context"; "os/exec")' + [Environment]::NewLine + 'func notifyCommand(ctx context.Context, text string) (*exec.Cmd,error) { panic("headless: toast") }')
$rel = "eval/page.go"
$src = [IO.File]::ReadAllText((Join-Path $root $rel))
if (!$src.Contains('openBrowser("http://" + host)')) { throw "Unexpected browser path" }
Write-HeadlessSource $rel ($src.Replace('openBrowser("http://" + host)', 'if host != "" { panic("headless: eval browser") }'))
$n=0
foreach ($rel in @("internal/guard/review.go","internal/guard/launch_windows_test.go","internal/guard/fake_test.go","internal/guard/program_test.go","internal/baseline/baseline_test.go","cmd/demo-wasm/main_test.go","eval/main.go","eval/git.go")) {
  $n++
  $src = [IO.File]::ReadAllText((Join-Path $root $rel))
  if (!$src.Contains('"syscall"')) { $src = $src.Replace('"os/exec"', '"os/exec"; "syscall"') }
  if ($rel -eq "internal/guard/review.go") {
    $token = 'cmd := exec.CommandContext(ctx, exe, "guard", "review", "--from-app")'
    if (!$src.Contains($token)) {throw "Unexpected review command"}
    $src = $src.Replace($token, $token + [Environment]::NewLine + 'cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}')
  } else {
    if (!$src.Contains("exec.Command(")) {throw "Unexpected launch in $rel"}
    $src = $src.Replace("exec.Command(", "headlessCommand$n(")
    $src += [Environment]::NewLine + "func headlessCommand$n(name string, args ...string) *exec.Cmd { cmd:=exec.Command(name,args...); cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true, CreationFlags:0x08000000}; return cmd }" + [Environment]::NewLine
  }
  Write-HeadlessSource $rel $src
}
$overlay = Join-Path $out overlay.json
[IO.File]::WriteAllText($overlay, (@{Replace=$files} | ConvertTo-Json))
$overlay

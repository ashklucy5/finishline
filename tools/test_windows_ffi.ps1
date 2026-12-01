$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$backend = Join-Path $repo "backend"
$output = Join-Path $backend "build\windows"
$source = Join-Path $backend "tests\native\windows\smoke.c"
$dll = Join-Path $output "finishline.dll"
$exe = Join-Path $output "ffi-smoke.exe"

$gcc = Get-Command gcc -ErrorAction Stop

if (!(Test-Path $dll)) {
    throw "Build the DLL first using build_windows_ffi.ps1."
}

& $gcc.Source -O2 -Wall -Wextra -o $exe $source

if ($LASTEXITCODE -ne 0) {
    throw "Native C test compilation failed."
}

& $exe $dll

if ($LASTEXITCODE -ne 0) {
    throw "Native C test failed."
}

Write-Host "Native FFI test passed." -ForegroundColor Green
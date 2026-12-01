$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$backend = Join-Path $repo "backend"
$output = Join-Path $backend "build\windows"

$gcc = Get-Command gcc -ErrorAction Stop
$gxx = Get-Command g++ -ErrorAction Stop

$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "1"
$env:CC = $gcc.Source
$env:CXX = $gxx.Source

New-Item -ItemType Directory -Path $output -Force |
    Out-Null

Write-Host "Building FINISHLINE Windows DLL..." -ForegroundColor Cyan

Push-Location $backend

try {
    go build -trimpath -buildmode=c-shared `
        -o (Join-Path $output "finishline.dll") `
        ./cmd/ffi

    if ($LASTEXITCODE -ne 0) {
        throw "Windows DLL compilation failed."
    }
}
finally {
    Pop-Location
}

$dll = Join-Path $output "finishline.dll"
$header = Join-Path $output "finishline.h"

if (!(Test-Path $dll) -or !(Test-Path $header)) {
    throw "Expected DLL or generated C header is missing."
}

Write-Host "DLL: $dll" -ForegroundColor Green
Write-Host "Header: $header" -ForegroundColor Green
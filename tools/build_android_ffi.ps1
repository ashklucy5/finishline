$ErrorActionPreference = "Stop"

Write-Host "`n===== FINISHLINE ANDROID GO BUILD =====" -ForegroundColor Cyan

$repo = Split-Path -Parent $PSScriptRoot
$backend = Join-Path $repo "backend"

$sdk = $env:ANDROID_SDK_ROOT

if (!$sdk) {
    $sdk = $env:ANDROID_HOME
}

if (!$sdk) {
    throw "Android SDK location not configured."
}

$ndk = Join-Path $sdk "ndk\28.2.13676358"

$bin = Join-Path $ndk `
    "toolchains\llvm\prebuilt\windows-x86_64\bin"

$clang = Join-Path $bin "clang.exe"
$clangxx = Join-Path $bin "clang++.exe"
$readelf = Join-Path $bin "llvm-readelf.exe"

foreach ($file in @($clang, $clangxx, $readelf)) {
    if (!(Test-Path $file)) {
        throw "Required Android NDK tool missing: $file"
    }
}

# Preserve existing process environment.
$names = @("GOOS", "GOARCH", "CGO_ENABLED", "CC", "CXX")
$previous = @{}

foreach ($name in $names) {
    $previous[$name] = [Environment]::GetEnvironmentVariable(
        $name, "Process"
    )
}

try {
    # Android ARM64 target configuration.
    $target = "aarch64-linux-android21"

    $env:GOOS = "android"
    $env:GOARCH = "arm64"
    $env:CGO_ENABLED = "1"

    # NDK Clang with explicit Android target.
    $env:CC = "$clang --target=$target"
    $env:CXX = "$clangxx --target=$target"

    Write-Host "`n--- BUILD CONFIGURATION ---" -ForegroundColor Yellow

    go env GOOS GOARCH CGO_ENABLED CC CXX

    # Prepare output directory.
    $output = Join-Path $backend "build\android\arm64-v8a"

    New-Item -ItemType Directory -Force -Path $output |
        Out-Null

    $library = Join-Path $output "libfinishline.so"

    # Build the actual Go FFI package.
    Write-Host "`n--- COMPILING GO SHARED LIBRARY ---" -ForegroundColor Yellow

    Push-Location $backend

    try {
        & go build -v -trimpath `
            -buildmode=c-shared `
            -o $library `
            ./cmd/ffi

        $buildExit = $LASTEXITCODE

        if ($buildExit -ne 0) {
            throw "Go Android compilation failed: $buildExit"
        }
    }
    finally {
        Pop-Location
    }

    # Verify generated files.
    $header = Join-Path $output "libfinishline.h"

    if (!(Test-Path $library)) {
        throw "Android shared library was not generated."
    }

    if (!(Test-Path $header)) {
        throw "Generated C header is missing."
    }

    # Verify ELF architecture.
    Write-Host "`n--- ELF VERIFICATION ---" -ForegroundColor Yellow

    $elf = & $readelf -h $library 2>&1
    $elfExit = $LASTEXITCODE

    if ($elfExit -ne 0) {
        throw "ELF inspection failed."
    }

    $elfText = $elf -join "`n"

    if ($elfText -notmatch "ELF64" -or
        $elfText -notmatch "AArch64") {
        throw "Unexpected Android library architecture."
    }

    $elf | ForEach-Object { Write-Host $_ }

    Write-Host "`n--- GENERATED FILES ---" -ForegroundColor Yellow

    Get-Item $library, $header |
        Select-Object Name, Length, FullName |
        Format-Table -AutoSize

    Write-Host "`n===== ANDROID GO BUILD PASSED =====" -ForegroundColor Green
}
finally {
    # Restore original environment.
    foreach ($name in $names) {
        [Environment]::SetEnvironmentVariable(
            $name, $previous[$name], "Process"
        )
    }
}
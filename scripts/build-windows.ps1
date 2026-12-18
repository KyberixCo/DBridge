#Requires -Version 5.1
<#
.SYNOPSIS
    Build the Windows desktop app from a skin directory.

.DESCRIPTION
    The skin's skin.json drives the frontend build (VITE_SKIN, app name,
    titles) and the Go link-time branding (window title, window background,
    window theme). The Windows executable and resource metadata take their name
    from wails.json, so the script swaps it for the build and restores the
    original file afterwards.

.PARAMETER Skin
    Skin to build: default (default) or sdevtool.

.PARAMETER Arch
    Windows architecture to target: amd64 (default) or arm64.

.PARAMETER Installer
    Also generate the NSIS installer (requires makensis in PATH).

.EXAMPLE
    .\scripts\build-windows.ps1
.EXAMPLE
    .\scripts\build-windows.ps1 -Skin sdevtool
.EXAMPLE
    .\scripts\build-windows.ps1 -Skin sdevtool -Installer
#>
[CmdletBinding()]
param(
    [ValidateSet("default", "sdevtool")]
    [string]$Skin = "default",
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [switch]$Installer
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$repoRoot = Split-Path -Parent $PSScriptRoot

$configPath = Join-Path $repoRoot "frontend/src/skins/$Skin/skin.json"
if (-not (Test-Path -LiteralPath $configPath)) {
    throw "unknown skin '$Skin' ($configPath not found)"
}

$skinConfig = Get-Content -Raw -LiteralPath $configPath | ConvertFrom-Json

function Get-SkinField {
    param([string]$Name)
    $property = $skinConfig.PSObject.Properties[$Name]
    if ($null -eq $property -or $null -eq $property.Value) {
        return ""
    }
    return [string]$property.Value
}

$binary = Get-SkinField "binary"
if ([string]::IsNullOrWhiteSpace($binary)) { $binary = "dbridge" }

$title = Get-SkinField "windowTitle"
if ([string]::IsNullOrWhiteSpace($title)) { $title = Get-SkinField "appName" }
if ([string]::IsNullOrWhiteSpace($title)) { $title = "DBridge" }

$background = Get-SkinField "windowBackground"
if ([string]::IsNullOrWhiteSpace($background)) { $background = "#050505" }

$theme = Get-SkinField "theme"
if ([string]::IsNullOrWhiteSpace($theme)) { $theme = "dark" }

if ($Installer -and -not (Get-Command makensis -ErrorAction SilentlyContinue)) {
    throw "Installer requested but makensis (NSIS) is not in PATH"
}

Push-Location $repoRoot
$wailsJsonPath = Join-Path $repoRoot "wails.json"
$originalWailsJson = [System.IO.File]::ReadAllText($wailsJsonPath)
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)

try {
    $wailsConfig = $originalWailsJson | ConvertFrom-Json
    $wailsConfig.name = $binary
    $wailsConfig.outputfilename = $binary
    $updatedWailsJson = $wailsConfig | ConvertTo-Json -Depth 10
    [System.IO.File]::WriteAllText($wailsJsonPath, $updatedWailsJson + "`n", $utf8NoBom)

    $env:VITE_SKIN = $Skin
    $ldflags = "-X 'main.appTitle=$title' -X main.appBackground=$background -X main.appTheme=$theme"
    $wailsArgs = @(
        "build",
        "-platform", "windows/$Arch",
        "-skipbindings",
        "-tags", "gotreesitter_no_copyleft",
        "-o", "$binary.exe",
        "-ldflags", $ldflags
    )
    if ($Installer) { $wailsArgs += "-nsis" }

    & wails @wailsArgs
    if ($LASTEXITCODE -ne 0) {
        throw "wails build failed with exit code $LASTEXITCODE"
    }
}
finally {
    [System.IO.File]::WriteAllText($wailsJsonPath, $originalWailsJson, $utf8NoBom)
    Remove-Item Env:VITE_SKIN -ErrorAction SilentlyContinue
    Pop-Location
}

$output = Join-Path $repoRoot "build/bin/$binary.exe"
if (-not (Test-Path -LiteralPath $output)) {
    throw "build finished but $output was not found"
}
Write-Host "build-windows: $Skin skin -> $output"

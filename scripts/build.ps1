# Windows 编译脚本
param(
    [string]$Version = "0.1.0",
    [string]$OutputDir = "dist"
)

$ErrorActionPreference = "Stop"

$BuildTime = Get-Date -Format "yyyyMMddHHmmss"
try {
    $GitCommit = (git rev-parse --short HEAD 2>$null)
} catch {
    $GitCommit = "unknown"
}

$LDFlags = "-ldflags '-X main.Version=$Version -X main.BuildTime=$BuildTime -X main.GitCommit=$GitCommit -w -s'"

if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

Write-Host "Building sdcli $Version for Windows..." -ForegroundColor Cyan

# 无CGO版本
Write-Host "Building purego version (CGO_ENABLED=0)..." -ForegroundColor Yellow
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build $LDFlags -o "$OutputDir\sdcli_windows_amd64_purego.exe" ./examples/...
if ($LASTEXITCODE -eq 0) {
    Write-Host "  Successfully built: $OutputDir\sdcli_windows_amd64_purego.exe" -ForegroundColor Green
} else {
    Write-Host "  Build failed!" -ForegroundColor Red
    exit 1
}

# CGO版本（需要MinGW）
Write-Host "Building CGO version (CGO_ENABLED=1)..." -ForegroundColor Yellow
$env:CGO_ENABLED = "1"
go build $LDFlags -o "$OutputDir\sdcli_windows_amd64.exe" ./examples/...
if ($LASTEXITCODE -eq 0) {
    Write-Host "  Successfully built: $OutputDir\sdcli_windows_amd64.exe" -ForegroundColor Green
} else {
    Write-Host "  CGO build skipped (requires MinGW)" -ForegroundColor Gray
}

Write-Host ""
Write-Host "Build completed! Output directory: $OutputDir" -ForegroundColor Cyan
Get-ChildItem $OutputDir | Format-Table -AutoSize

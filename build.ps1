$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot "frontend")
npm.cmd ci --no-audit --no-fund
if ($LASTEXITCODE) {throw 'UI dependency install failed'}
npm.cmd run build
if ($LASTEXITCODE) {throw 'UI build failed'}
Set-Location (Join-Path $PSScriptRoot "desktop")
$env:CGO_ENABLED='0'
$env:GOOS='windows'
$env:GOARCH='amd64'
go test -trimpath .
if ($LASTEXITCODE) { throw 'Failed checks' }
go build -trimpath -ldflags='-s -w -H=windowsgui' -o ../release/VOID-Control.exe .
if ($LASTEXITCODE) {throw 'Windows build failed'}
$env:GOOS='darwin'
$env:GOARCH='arm64'
go build -trimpath -ldflags='-s -w' -o ../release/checkmac .
if ($LASTEXITCODE) { throw 'Mac build failed' }
python -B ../package-mac.py
if ($LASTEXITCODE) { throw 'Mac packaging failed' }

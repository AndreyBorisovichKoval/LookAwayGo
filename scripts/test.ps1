param([switch]$Native)
$ErrorActionPreference = 'Stop'
$previousNative = $env:LOOKAWAY_NATIVE_TEST
$previousCgo = $env:CGO_ENABLED
$previousCache = $env:GOCACHE
Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
try {
    $env:CGO_ENABLED = '0'
    if (-not $env:GOCACHE) { $env:GOCACHE = Join-Path (Get-Location) '.cache/build' }
    if ($Native) { $env:LOOKAWAY_NATIVE_TEST = '1' } else { $env:LOOKAWAY_NATIVE_TEST = '0' }
    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }
    go test -count=1 -timeout 60s -v ./...
    if ($LASTEXITCODE -ne 0) { throw 'Tests failed' }
} finally {
    $env:LOOKAWAY_NATIVE_TEST = $previousNative
    $env:CGO_ENABLED = $previousCgo
    $env:GOCACHE = $previousCache
    Pop-Location
}

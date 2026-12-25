param([switch]$Gallery, [string]$OutputDirectory = 'C:\App_LookAwayGo')
$ErrorActionPreference = 'Stop'
$previousCgo = $env:CGO_ENABLED
$previousCache = $env:GOCACHE
Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
try {
    $env:CGO_ENABLED = '0'
    if (-not $env:GOCACHE) { $env:GOCACHE = Join-Path (Get-Location) '.cache/build' }
    if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') { throw 'Build on Windows x64 with GOARCH=amd64.' }
    New-Item -ItemType Directory -Path dist -Force | Out-Null
    if ($Gallery) {
        go run ./cmd/gallery
        if ($LASTEXITCODE -ne 0) { throw 'Gallery failed' }
    }
    $version = go run ./cmd/resources
    if ($LASTEXITCODE -ne 0) { throw 'Resource generation failed' }
    New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null
    $target = Join-Path (Resolve-Path -LiteralPath $OutputDirectory).Path 'LookAwayGo.exe'
    go build -trimpath -ldflags '-s -w -H=windowsgui' -o $target ./cmd/lookawaygo
    if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
    if ((Get-Item -LiteralPath $target).VersionInfo.ProductVersion -ne $version) { throw 'EXE version mismatch' }
    if ((Get-Item -LiteralPath $target).VersionInfo.IsPreRelease) { throw 'Stable release marked as prerelease' }
    $package = "dist/LookAwayGo-$version-win-x64.zip"
    $files = @($target,'docs/QUICKSTART.txt','LICENSE.txt','THIRD_PARTY_NOTICES.txt')
    Compress-Archive -LiteralPath $files -DestinationPath $package -Force
    Get-Item -LiteralPath $target,$package | Select-Object FullName,Length
} finally {
    $env:CGO_ENABLED = $previousCgo
    $env:GOCACHE = $previousCache
    Pop-Location
}

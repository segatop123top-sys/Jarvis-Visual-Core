$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
$env:PATH = "$HOME\.tools\go1.27.5\go\bin;" + $env:PATH
$env:GOTOOLCHAIN = 'local'
$winres = "$HOME\.tools\bin\go-winres.exe"
if (Test-Path -LiteralPath $winres) {
    & $winres simply --arch amd64 --out icon --icon assets/jarvis.ico --manifest gui `
        --file-version 1.2.0.0 --product-version 1.2.0.0 `
        --file-description 'J.A.R.V.I.S. Agent (Beta)' --product-name 'JARVIS Agent (Beta)' `
        --copyright 'FEP mods / OpenUltron (Apache-2.0)' --original-filename 'Jarvis.exe'
}
New-Item -ItemType Directory -Force -Path out | Out-Null
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o out/Jarvis.exe .
if ($LASTEXITCODE -ne 0) {throw 'Jarvis build failed'}
Write-Output (Join-Path $root 'out\Jarvis.exe')

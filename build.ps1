$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
if (Test-Path .\env.ps1) { . .\env.ps1 }
$version = (Get-Content package.json -Raw | ConvertFrom-Json).version
function Invoke-Step([string]$Name, [scriptblock]$Command) {
    Write-Host "== $Name"
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "$Name failed" }
}
if (-not (Test-Path node_modules)) { Invoke-Step 'Install' { npm ci } }
Invoke-Step 'Interface' { npm run build }
Invoke-Step 'Resources' { go run ./build/resources $version }
$flags = "-s -w -H windowsgui -X main.version=$version"
Invoke-Step 'LagGo.exe' { go build -trimpath -tags 'desktop,production' -ldflags $flags -o build/bin/LagGo.exe . }
Invoke-Step 'Installer' { makensis /V2 /INPUTCHARSET UTF8 "/DVERSION=$version" build/installer/LagGo.nsi }
Get-ChildItem build/bin | Select-Object Name, @{ n = 'MB'; e = { [math]::Round($_.Length / 1MB, 1) } }

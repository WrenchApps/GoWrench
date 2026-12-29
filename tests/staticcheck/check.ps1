$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
Set-Location $root
# Use stable keys so line shifts don't hide new diagnostics in existing files.
$diagnostics = go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 "-checks=inherit,SA9003" -f json -fail=none ./...
if ($LASTEXITCODE) { throw 'Staticcheck execution failed' }
$actual = @($diagnostics | ConvertFrom-Json | ForEach-Object {
    $path = [IO.Path]::GetRelativePath($root, $_.location.file).Replace('\', '/')
    "$path $($_.code) $($_.message -replace '\s+', ' ')"
})
$baseline = @(Get-Content "$PSScriptRoot/baseline.txt")
$diff = Compare-Object $baseline $actual -CaseSensitive
if ($diff) {
    $diff | ForEach-Object { Write-Host "$($_.SideIndicator) $($_.InputObject)" }
    throw 'Fix new diagnostics (=>) and delete resolved entries (<=) from baseline.txt'
}
Write-Host "Staticcheck passed with $($baseline.Count) known diagnostics."

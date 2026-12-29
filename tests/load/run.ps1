param([ValidateSet('smoke','load','stress','spike','soak','all')][string]$Profile = 'smoke',
      [ValidatePattern('^[1-9][0-9]*[smh]$')][string]$SoakDuration = '5m')
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$project = 'gwload' + [guid]::NewGuid().ToString('N').Substring(0,12)
$compose = @('compose','-p',$project,'-f',(Join-Path $PSScriptRoot 'compose.yaml'))
docker run --rm -v "${root}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 go build -o /tmp/gateway ./app/cmd
if ($LASTEXITCODE) { throw 'Build failed' }
try {
    docker @compose up -d --wait --wait-timeout 150 gateway
    if ($LASTEXITCODE) { throw 'Gateway startup failed' }
    $profiles = if ($Profile -eq 'all') { 'smoke','load','stress','spike','soak' } else { $Profile }
    foreach ($name in $profiles) {
        Write-Host "Profile $name"
        docker @compose run --rm --no-deps load run -q -e "PROFILE=$name" -e "SOAK_DURATION=$SoakDuration" /flow.js
        if ($LASTEXITCODE) { throw "Load test failed for $name" }
    }
} finally {
    docker @compose down -v
    if ($LASTEXITCODE) { throw "Cleanup failed for $project" }
}

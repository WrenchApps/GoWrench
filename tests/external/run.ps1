param([ValidateSet('core','kafka','dynamodb','sns')][string]$Service = 'core')
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$project = 'gwtests' + [guid]::NewGuid().ToString('N').Substring(0, 12)
$compose = @('compose', '-p', $project, '-f', (Join-Path $PSScriptRoot 'compose.yaml'))

# Compile only, so the disposable network needs no internet access.
docker run --rm -v "${root}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 go test -tags=external -run '^$' ./tests/external
if ($LASTEXITCODE -ne 0) { throw 'External test build failed' }

if ($Service -ne 'core') {
    $compose += @('-f', (Join-Path $PSScriptRoot 'brokers.yaml'))
}
try {
    if ($Service -eq 'core') {
        docker @compose run --rm -e GOWRENCH_STRICT_REGRESSION suite go test -tags=external -count=1 -timeout=60s -v -run '^TestServices$' ./tests/external
        if ($LASTEXITCODE) { throw 'Core suite failed' }
        docker @compose run --rm suite go test -tags=external -count=1 -timeout=30s -v -run '^TestCombinedPolicies$' ./tests/external
    } else {
        docker @compose up -d --wait --wait-timeout 120 $Service
        if ($LASTEXITCODE -ne 0) { throw "Startup failed for $Service" }
        $pattern = '(?i)^Test' + $Service + '$'
        docker @compose run --rm --no-deps --use-aliases suite go test -tags=external -count=1 -timeout=60s -v -run $pattern ./tests/external
    }
    if ($LASTEXITCODE -ne 0) { throw 'External test suite failed' }
} finally {
    docker @compose down -v
    if ($LASTEXITCODE -ne 0) { throw "Cleanup failed for $project" }
}

$ErrorActionPreference = 'Stop'
$project = 'gwrestart' + [guid]::NewGuid().ToString('N').Substring(0,12)
$compose = @('compose','-p',$project,'-f',"$PSScriptRoot/compose.yaml",'-f',"$PSScriptRoot/brokers.yaml")
$name = $project + '-client'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
docker run --rm -v "${root}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 go test -tags=external -run '^$' ./tests/external
if ($LASTEXITCODE) { throw 'Build failed' }
try {
    docker @compose up -d --wait --wait-timeout 90 redis nats kafka
    if ($LASTEXITCODE) { throw 'Startup failed' }
    docker @compose run -d --no-deps --name $name -e GW_RESTART_TEST=1 suite go test -v -tags=external -count=1 -timeout=150s -run '^TestBrokerRecovery$' ./tests/external
    if ($LASTEXITCODE) { throw 'Client failed' }
    $deadline = (Get-Date).AddSeconds(60)
    while (-not (docker logs $name | Select-String READY_FOR_RESTART)) {
        if ((Get-Date) -gt $deadline -or (docker inspect -f '{{.State.Running}}' $name) -ne 'true') { throw 'Client did not reach restart point' }
        Start-Sleep -Seconds 1
    }
    docker @compose stop redis nats kafka
    if ($LASTEXITCODE) { throw 'Stop failed' }
    docker exec $name touch /tmp/offline
    if ($LASTEXITCODE) { throw 'Cannot signal outage' }
    $deadline = (Get-Date).AddSeconds(40)
    while (-not (docker logs $name | Select-String OUTAGE_REQUESTS_SENT)) {
        if ((Get-Date) -gt $deadline -or (docker inspect -f '{{.State.Running}}' $name) -ne 'true') { throw 'Outage requests did not complete' }
        Start-Sleep -Seconds 1
    }
    docker @compose up -d --wait --wait-timeout 60 redis nats kafka
    if ($LASTEXITCODE) { throw 'Recovery failed' }
    docker exec $name touch /tmp/restored
    if ($LASTEXITCODE) { throw 'Cannot resume client' }
    if ((docker wait $name) -ne '0') { throw 'Recovery assertions failed' }
} finally {
    docker logs $name
    docker rm -f $name | Out-Null
    docker @compose down -v --remove-orphans
    if ($LASTEXITCODE) { throw "Cleanup failed for $project" }
}

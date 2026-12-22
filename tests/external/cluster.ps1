$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$project = 'gwcluster' + [guid]::NewGuid().ToString('N').Substring(0,12)
$compose = @('compose','-p',$project,'-f',"$PSScriptRoot/compose.yaml")
$baseline = '9df8b01a930f86f2bb830a4cc7035eaad9232ec2'
$tmp = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) $project)
$volume = $null
try {
    git -C $root archive --format=tar --output="$tmp/base.tar" $baseline -- go.mod go.sum app ':(exclude)app/**/.ENV*'
    if ($LASTEXITCODE) { throw 'Fetch the baseline commit before running cluster.ps1' }
    # Keep container-owned binaries off the Linux runner's filesystem.
    docker volume create $project | Out-Null
    if ($LASTEXITCODE) { throw 'Cannot create cluster build volume' }
    $volume = $project
    $build = @'
mkdir /tmp/base
cd /tmp/base
tar xf /input/base.tar
go build -mod=readonly -o /out/previous ./app/cmd
cd /src
go build -mod=readonly -o /out/current ./app/cmd
go build -race -mod=readonly -o /out/cold ./app/cmd
go test -tags=external -run "^$" ./tests/external
'@
    # The container cannot rely on Git ownership of the mounted checkout.
    docker run --rm -e GOFLAGS=-buildvcs=false -v "${tmp}:/input:ro" -v "${volume}:/out" -v "${root}:/src:ro" -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 sh -ec ($build.Replace("`r", ""))
    if ($LASTEXITCODE) { throw 'Cluster build failed' }
    docker @compose run --rm -v "${volume}:/fixtures:ro" -e GOFLAGS=-buildvcs=false -e GW_CLUSTER=1 -e GOWRENCH_STRICT_REGRESSION suite go test -v -tags=external -count=1 -timeout=150s -run '^TestCluster$' ./tests/external
    if ($LASTEXITCODE) { throw 'Cluster assertions failed' }
} finally {
    docker @compose down -v
    if ($volume) { docker volume rm $volume | Out-Null }
    $archive = Join-Path $tmp.FullName 'base.tar'
    if (Test-Path -LiteralPath $archive) { Remove-Item -LiteralPath $archive }
    [IO.Directory]::Delete($tmp.FullName)
}

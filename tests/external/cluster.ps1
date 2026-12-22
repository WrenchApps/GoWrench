$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$project = 'gwcluster' + [guid]::NewGuid().ToString('N').Substring(0,12)
$compose = @('compose','-p',$project,'-f',"$PSScriptRoot/compose.yaml")
$baseline = '9df8b01a930f86f2bb830a4cc7035eaad9232ec2'
$tmp = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) $project)
try {
    git -C $root archive --format=tar --output="$tmp/base.tar" $baseline -- go.mod go.sum app ':(exclude)app/**/.ENV*'
    if ($LASTEXITCODE) { throw 'Fetch the baseline commit before running cluster.ps1' }
    docker run --rm -v "${tmp}:/out" -v "${root}:/src:ro" -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 sh -ec 'mkdir /tmp/base && cd /tmp/base && tar xf /out/base.tar && go build -mod=readonly -o /out/previous ./app/cmd && cd /src && go build -mod=readonly -o /out/current ./app/cmd && go build -race -mod=readonly -o /out/cold ./app/cmd && go test -tags=external -run "^$" ./tests/external'
    if ($LASTEXITCODE) { throw 'Cluster build failed' }
    docker @compose run --rm -v "${tmp}:/fixtures:ro" -e GW_CLUSTER=1 -e GOWRENCH_STRICT_REGRESSION suite go test -v -tags=external -count=1 -timeout=150s -run '^TestCluster$' ./tests/external
    if ($LASTEXITCODE) { throw 'Cluster assertions failed' }
} finally {
    docker @compose down -v
    foreach ($file in 'base.tar','previous','current','cold') {
        $path = Join-Path $tmp.FullName $file
        if (Test-Path -LiteralPath $path) { Remove-Item -LiteralPath $path }
    }
    [IO.Directory]::Delete($tmp.FullName)
}

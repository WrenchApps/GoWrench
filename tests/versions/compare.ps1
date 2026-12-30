param(
    [Parameter(Mandatory)][string]$Baseline,
    [string]$Candidate = 'HEAD',
    [switch]$OriginalExamples
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$tmp = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString('N')))
try {
    $fixtures = Join-Path $root 'docs/examples'
    foreach ($label in 'Baseline','Candidate') {
        $ref = if ($label -eq 'Baseline') { $Baseline } else { $Candidate }
        $sha = git -C $root rev-parse --verify --end-of-options "$ref^{commit}"
        if ($LASTEXITCODE -ne 0) { throw "Unknown revision $ref" }
        Write-Host "$label $sha"
        if ($OriginalExamples -and $label -eq 'Baseline') {
            $fixtures = $tmp.FullName
            foreach ($name in 'hello.yaml','flow.yaml') {
                $yaml = git -C $root show "${sha}:docs/examples/$name"
                if ($LASTEXITCODE -ne 0) { throw "Missing $name in baseline" }
                $yaml | Set-Content -LiteralPath (Join-Path $fixtures $name) -Encoding utf8NoBOM
            }
        }
        $archive = Join-Path $tmp.FullName "$label.tar"
        git -C $root archive --format=tar --output=$archive $sha -- go.mod go.sum app ':(glob)storage/**/*.go' ':(exclude)app/**/.ENV*'
        if ($LASTEXITCODE -ne 0) { throw "Archive failed for $sha" }
        docker run --rm -v "$($tmp.FullName):/out" -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build -e "LABEL=$label" golang:1.26 sh -ec 'mkdir /tmp/src && cd /tmp/src && tar xf /out/$LABEL.tar && go build -mod=readonly -o /out/$LABEL ./app/cmd'
        if ($LASTEXITCODE -ne 0) { throw "Build failed for $sha" }
    }
    docker run --rm --network none -v "$($tmp.FullName):/binfiles:ro" -v "${fixtures}:/fixtures:ro" -v "${PSScriptRoot}:/checks:ro" golang:1.26 bash /checks/probe.sh
    if ($LASTEXITCODE -ne 0) { throw 'Comparison failed. Review the probe output.' }
} finally {
    foreach ($file in 'Baseline','Candidate','Baseline.tar','Candidate.tar','hello.yaml','flow.yaml') {
        $path = Join-Path $tmp.FullName $file
        # Unlink inside our private directory without changing Docker-owned file attributes.
        [IO.File]::Delete($path)
    }
    [IO.Directory]::Delete($tmp.FullName)
}

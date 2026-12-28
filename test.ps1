# The InkFoundry gate: formatting, vet, staticcheck, the whole suite and the coverage floor.
#
#   ./test.ps1
#
# Read the exit code: 0 means every step passed. There is no switch to skip a step.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

# Held at 100%: the layers a machine can exercise with no tablet, network, disk or clock.
$floored = @('./internal/domain', './internal/application')

function Step($name, [scriptblock]$body) {
    Write-Host "== $name"
    & $body
    if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: $name"; exit 1 }
}

Write-Host '== gofmt'
$unformatted = gofmt -l cmd internal tests
if ($LASTEXITCODE -ne 0 -or $unformatted) { Write-Host "FAIL: not gofmt-clean: $unformatted"; exit 1 }

Step 'go vet' { go vet ./... }
Step 'staticcheck' { go run honnef.co/go/tools/cmd/staticcheck@latest ./... }
Step 'tests' { go test -count=1 ./... }

$record = Join-Path ([IO.Path]::GetTempPath()) "inkfoundry-cover-$PID.out"
try {
    Step "coverage of $($floored -join ', ')" { go test -count=1 "-coverprofile=$record" @floored }
    # A total rounds to 100.0 with a few statements unrun, so the record is asked for each one: its
    # lines end in how many statements a part has and how often it ran.
    $unrun = Get-Content $record | Where-Object { $_ -match '\s[1-9]\d*\s0$' }
} finally {
    Remove-Item -Force -ErrorAction Ignore $record
}
if ($unrun) { $unrun | Write-Host; Write-Host 'FAIL: statements that no test runs'; exit 1 }
Write-Host 'PASS'
exit 0

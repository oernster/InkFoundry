# The InkFoundry gate: the page (lint, types, tests, build), then the program (formatting, vet,
# staticcheck, the whole suite and the coverage floor). The page is first: the program carries it.
#
#   ./test.ps1
#
# Read the exit code: 0 means every step passed. There is no switch to skip a step.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

# Held at 100%: the layers a machine can exercise with no tablet, network, disk or clock.
$floored = @('./internal/domain', './internal/application', './internal/window')

function Step($name, [scriptblock]$body) {
    Write-Host "== $name"
    & $body
    if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: $name"; exit 1 }
}

# The shared module that looks places up is fetched beside this repository when it is missing.
& (Join-Path $root 'common.ps1') | Out-Null

Push-Location frontend
try {
    if (-not (Test-Path node_modules)) { Step 'npm install' { npm install } }
    Step 'page tests' { npm test }
    # The build script runs eslint and the type checker before it bundles.
    Step 'page build' { npm run build }
} finally {
    Pop-Location
}

Write-Host '== gofmt'
$unformatted = gofmt -l (Get-Item *.go).Name cmd frontend/page.go installer internal tests
if ($LASTEXITCODE -ne 0 -or $unformatted) { Write-Host "FAIL: not gofmt-clean: $unformatted"; exit 1 }

Step 'go vet' { go vet ./... }
# Without these tags Wails is only a stand-in, so what ships would not be compiled here at all.
Step 'go vet of what ships' { go vet -tags 'desktop,production' . ./installer }
# The window needs a Mac (builddmg.sh) or Linux (build_flatpak.sh) to compile; everything behind it is
# held to compile for both here.
foreach ($other in @('macOS', 'darwin', 'arm64'), @('Linux', 'linux', 'amd64')) {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $other[1], $other[2], '0'
    try { Step "go vet for $($other[0])" { go vet ./... } } finally { Remove-Item env:GOOS, env:GOARCH, env:CGO_ENABLED }
}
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

# Builds InkFoundry and the setup program that installs it.
#
#   ./build.ps1
#
# Output, both of them files of a release:
#   build/bin/InkFoundrySetup.exe  what people download; it carries InkFoundry inside it
#   build/bin/InkFoundry.exe       what an installed InkFoundry fetches to update itself
#
# The gate runs first and cannot be skipped: a gate that can be skipped is skipped on the day it
# would have caught something. It also builds the page, which the program carries inside it.
#
# The version comes from VERSION alone. It reaches each program through -ldflags and its
# properties through a file written here, never committed.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$name = 'InkFoundry'
$setup = 'InkFoundrySetup'
$maxBytes = 30MB # NFR-SIZE-001, for each file
$out = Join-Path $root 'build/bin'

& (Join-Path $root 'test.ps1')
if ($LASTEXITCODE -ne 0) { throw 'The gate failed, so nothing was built.' }

$version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim()
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw "VERSION holds '$version', not major.minor.patch" }
$icon = Join-Path $root 'assets/app-icon.ico'
if (-not (Test-Path $icon)) { throw 'Missing assets/app-icon.ico: run python tools/genicons.py first.' }

# Build makes the program whose main package is in $folder. Wails takes the icon and the properties
# from its build/windows and makes up its own where a file is missing, so both are written first.
function Build($folder, $file, $description) {
    Write-Host "== build $file $version"
    $windows = Join-Path $folder 'build/windows'
    New-Item -ItemType Directory -Force -Path $windows | Out-Null
    Copy-Item $icon (Join-Path $windows 'icon.ico') -Force
    $properties = [ordered]@{
        fixed = [ordered]@{ file_version = $version }
        info  = [ordered]@{ '0000' = [ordered]@{
                FileVersion = $version; ProductVersion = $version; ProductName = $name; FileDescription = $description
                CompanyName = 'Oliver Ernster'; LegalCopyright = [char]0x00A9 + ' Oliver Ernster'
                Comments = 'Your gateway to the PaperDev ecosystem.'
            } }
    }
    $properties | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $windows 'info.json') -Encoding utf8
    Push-Location $folder
    try {
        # The page is built already (-s), nothing uses the bindings Wails writes (-skipbindings) and
        # go.mod stays as it is committed (-m, -nosyncgomod).
        wails build -s -m -nosyncgomod -skipbindings -trimpath -ldflags "-s -w -X main.version=$version"
        if ($LASTEXITCODE -ne 0) { throw "wails build of $file failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
    }
    $built = Join-Path $folder "build/bin/$file"
    $size = (Get-Item $built).Length
    if ($size -gt $maxBytes) { throw "$file has $size bytes; the limit is $maxBytes" }
    Write-Host ("Built {0} {1}, {2:N1} MB" -f $file, $version, ($size / 1MB))
}

# A setup left by an earlier build must not pass for this one's.
Remove-Item -Force -ErrorAction Ignore (Join-Path $out "$setup.exe")
Build $root "$name.exe" $name

$payload = Join-Path $root 'installer/payload.gz'
try {
    $from = [IO.File]::OpenRead((Join-Path $out "$name.exe"))
    $to = [IO.Compression.GZipStream]::new([IO.File]::Create($payload), [IO.Compression.CompressionLevel]::SmallestSize)
    try { $from.CopyTo($to) } finally { $to.Dispose(); $from.Dispose() }
    Build (Join-Path $root 'installer') "$setup.exe" "$name Setup"
} finally {
    # It is committed empty, so that no copy of the program ends up in a commit.
    [IO.File]::WriteAllBytes($payload, [byte[]]::new(0))
}
Copy-Item (Join-Path $root "installer/build/bin/$setup.exe") (Join-Path $out "$setup.exe") -Force
Write-Host "Done: build/bin/$setup.exe and build/bin/$name.exe, $version"
exit 0

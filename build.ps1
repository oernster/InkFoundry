# Builds InkFoundry: one file, which is the whole program. Nothing has to be installed.
#
#   ./build.ps1
#
# Output: build/bin/InkFoundry.exe
#
# The gate runs first and cannot be skipped: a gate that can be skipped is skipped on the day it
# would have caught something. It also builds the page, which the program carries inside it.
#
# The version comes from VERSION alone. It reaches the program through -ldflags and its
# properties through a file written here, never committed.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$name = 'InkFoundry'
$maxBytes = 30MB # NFR-SIZE-001

& (Join-Path $root 'test.ps1')
if ($LASTEXITCODE -ne 0) { throw 'The gate failed, so nothing was built.' }

$version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim()
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw "VERSION holds '$version', not major.minor.patch" }
$icon = Join-Path $root 'assets/app-icon.ico'
if (-not (Test-Path $icon)) { throw 'Missing assets/app-icon.ico: run python tools/genicons.py first.' }

# Wails takes the icon and the properties from build/windows and makes up its own where a file is
# missing, so both are written before it runs.
$windows = Join-Path $root 'build/windows'
New-Item -ItemType Directory -Force -Path $windows | Out-Null
Copy-Item $icon (Join-Path $windows 'icon.ico') -Force
$properties = [ordered]@{
    fixed = [ordered]@{ file_version = $version }
    info  = [ordered]@{ '0000' = [ordered]@{
            FileVersion = $version; ProductVersion = $version; ProductName = $name; FileDescription = $name
            CompanyName = 'Oliver Ernster'; LegalCopyright = [char]0x00A9 + ' Oliver Ernster'
            Comments = 'Your gateway to the PaperDev ecosystem.'
        } }
}
$properties | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $windows 'info.json') -Encoding utf8

Write-Host "== build $name $version"
# The page is built already (-s), nothing uses the bindings Wails writes (-skipbindings) and go.mod
# stays as it is committed (-m, -nosyncgomod).
wails build -s -m -nosyncgomod -skipbindings -trimpath -ldflags "-s -w -X main.version=$version"
if ($LASTEXITCODE -ne 0) { throw "wails build failed with exit code $LASTEXITCODE" }

$size = (Get-Item (Join-Path $root "build/bin/$name.exe")).Length
if ($size -gt $maxBytes) { throw "$name.exe has $size bytes; the limit is $maxBytes" }
Write-Host ("Done: build/bin/{0}.exe, {1}, {2:N1} MB" -f $name, $version, ($size / 1MB))
exit 0

# Builds GitDateEditor for Windows (the machine you're running this on).
#
# IMPORTANT: since the app now embeds a native webview window (WebView2),
# it uses CGO and links against Windows-specific libraries, so it can only
# be built here for Windows itself - not cross-compiled to macOS/Linux from
# this script anymore. Use build.sh on a Mac/Linux machine for those, or the
# GitHub Actions workflow in .github/workflows/build.yml to build all three
# platforms automatically in CI.
#
# Requirements: a C compiler on PATH (e.g. via https://github.com/niXman/mingw-builds-binaries
# or MSYS2's mingw-w64-x86_64-gcc), plus `go mod tidy` run once beforehand.

New-Item -ItemType Directory -Force -Path dist | Out-Null

$env:CGO_ENABLED = "1"
$env:CC = "C:\msys64\mingw64\bin\gcc.exe"

$env:CGO_ENABLED = "1"
Remove-Item Env:\GOOS -ErrorAction SilentlyContinue
Remove-Item Env:\GOARCH -ErrorAction SilentlyContinue

Write-Host "Building Windows amd64..."
go build -ldflags="-H windowsgui" -o dist/GitDateEditor-windows-amd64.exe .

Write-Host "Done. Binary is in ./dist"

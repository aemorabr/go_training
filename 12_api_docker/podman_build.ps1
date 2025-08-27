param()

Set-Location $PSScriptRoot
Write-Host "Building container image with podman using parent directory as build context..."

# Use the parent directory as build context so the repo level go.mod is available
podman build -t go-api:local -f Dockerfile ..
$rc = $LASTEXITCODE
if ($rc -ne 0) { Write-Error "podman build failed with exit code $rc"; exit $rc }
Write-Host "podman build succeeded"

param()

Set-Location $PSScriptRoot
Write-Host "Building api.exe from cmd/api..."
go build -o api.exe ./cmd/api
if ($LASTEXITCODE -ne 0) { Write-Error "Build failed"; exit 1 }

Write-Host "Starting api.exe..."
$p = Start-Process -FilePath .\api.exe -PassThru
Start-Sleep -Milliseconds 400

try {
    Write-Host "Testing GET /"
    curl.exe http://localhost:8080/

    Write-Host "Testing POST /messages"
    curl.exe -X POST -H "Content-Type: application/json" -d '{"message":"hello from ps"}' http://localhost:8080/messages

    Write-Host "Testing GET /messages"
    curl.exe http://localhost:8080/messages

    Write-Host "Fetching OpenAPI /openapi.yaml"
    curl.exe http://localhost:8080/openapi.yaml

    Write-Host "Fetching Docs /docs"
    curl.exe http://localhost:8080/docs
}
finally {
    if ($p) {
        Write-Host "Stopping api.exe (PID $($p.Id))"
        Stop-Process -Id $p.Id -Force
    }
}

Write-Host "Done."

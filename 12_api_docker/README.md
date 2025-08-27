# 12_api_docker

Simple HTTP API and Docker example.

Build and run with Docker:

```powershell
cd c:\Projects\go_training\12_api_docker
docker build -t go-api .
docker run --rm -p 8080:8080 go-api

# or with docker-compose
docker-compose up --build
```

Test:

```powershell
curl http://localhost:8080/
```

API usage examples:

Windows (PowerShell) - build & run locally:

```powershell
cd C:\Projects\go_training\12_api_docker
# build a Windows executable
go build -o api.exe .

# run in foreground
.\api.exe

# (or start in background and stop later)
$p = Start-Process -FilePath .\api.exe -PassThru
Start-Sleep -Milliseconds 300
curl.exe http://localhost:8080/
Stop-Process -Id $p.Id -Force
```

API usage examples (PowerShell / Windows):

1) Create a message (POST)

```powershell
curl.exe -X POST -H "Content-Type: application/json" -d '{"message":"hello"}' http://localhost:8080/messages
```

2) List messages (GET)

```powershell
curl.exe http://localhost:8080/messages
```

3) Update a message (PUT)

```powershell
curl.exe -X PUT -H "Content-Type: application/json" -d '{"message":"updated"}' http://localhost:8080/messages/1
```

OpenAPI spec is available at `/openapi.yaml` when the server is running.


$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
if (!(Test-Path .env)) {
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    $bytes = New-Object byte[] 32
    $rng.GetBytes($bytes)
    $secret = [Convert]::ToBase64String($bytes)
    $rng.Dispose()
    (Get-Content .env.example -Raw).Replace('JWT_SECRET=', "JWT_SECRET=$secret") | Set-Content .env -Encoding ascii
}
go mod tidy
if ($LASTEXITCODE -ne 0) { throw 'go mod tidy failed' }
go install github.com/swaggo/swag/cmd/swag@v1.16.4
if ($LASTEXITCODE -ne 0) { throw 'swag installation failed' }
& "$(go env GOPATH)\bin\swag.exe" init --parseInternal
if ($LASTEXITCODE -ne 0) { throw 'Swagger generation failed' }
Write-Host 'Setup completed. Configure POSTGRES_PASSWORD in .env before running go run .'
if (!(Test-NetConnection -ComputerName 127.0.0.1 -Port 5432 -InformationLevel Quiet)) {
    Write-Warning 'PostgreSQL is not reachable on port 5432. Check the Windows service or your configured port.'
}

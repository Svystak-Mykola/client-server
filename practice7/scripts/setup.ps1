$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if (-not (Get-Command protoc -ErrorAction SilentlyContinue)) { throw 'Install protoc and add its bin directory to PATH first.' }
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5
if ($LASTEXITCODE -ne 0) { throw 'protoc-gen-go installation failed' }
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
if ($LASTEXITCODE -ne 0) { throw 'protoc-gen-go-grpc installation failed' }
$bin = go env GOBIN
if (-not $bin) { $bin = Join-Path (go env GOPATH) 'bin' }
$env:Path = "$bin;$env:Path"
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/media.proto
if ($LASTEXITCODE -ne 0) { throw 'Protobuf generation failed' }
go mod tidy
if ($LASTEXITCODE -ne 0) { throw 'go mod tidy failed' }

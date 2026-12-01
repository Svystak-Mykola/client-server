@echo off
cd /d "%~dp0"
go run ./certgen
exit /b %errorlevel%

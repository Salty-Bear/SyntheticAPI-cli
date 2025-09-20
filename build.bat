@echo off

REM Syntra CLI Build Script for Windows

set APP_NAME=syntra
if "%VERSION%"=="" set VERSION=1.0.0

for /f "tokens=*" %%i in ('powershell -Command "Get-Date -UFormat '%%Y-%%m-%%dT%%H:%%M:%%SZ'"') do set BUILD_TIME=%%i
for /f "tokens=*" %%i in ('git rev-parse --short HEAD 2^>nul') do set GIT_COMMIT=%%i
if "%GIT_COMMIT%"=="" set GIT_COMMIT=unknown

set LDFLAGS=-X main.Version=%VERSION% -X main.BuildTime=%BUILD_TIME% -X main.GitCommit=%GIT_COMMIT%

echo Building Syntra CLI v%VERSION%
echo Git commit: %GIT_COMMIT%
echo Build time: %BUILD_TIME%
echo.

REM Create build directory
if not exist dist mkdir dist

echo Building for windows/amd64...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\%APP_NAME%-windows-amd64.exe .
if %errorlevel% neq 0 (
    echo ❌ Failed to build for windows/amd64
    exit /b 1
)
echo ✅ Built: dist\%APP_NAME%-windows-amd64.exe

echo Building for windows/386...
set GOOS=windows
set GOARCH=386
go build -ldflags="%LDFLAGS%" -o dist\%APP_NAME%-windows-386.exe .
if %errorlevel% neq 0 (
    echo ❌ Failed to build for windows/386
    exit /b 1
)
echo ✅ Built: dist\%APP_NAME%-windows-386.exe

echo Building for linux/amd64...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\%APP_NAME%-linux-amd64 .
if %errorlevel% neq 0 (
    echo ❌ Failed to build for linux/amd64
    exit /b 1
)
echo ✅ Built: dist\%APP_NAME%-linux-amd64

echo Building for darwin/amd64...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="%LDFLAGS%" -o dist\%APP_NAME%-darwin-amd64 .
if %errorlevel% neq 0 (
    echo ❌ Failed to build for darwin/amd64
    exit /b 1
)
echo ✅ Built: dist\%APP_NAME%-darwin-amd64

echo Building for darwin/arm64...
set GOOS=darwin
set GOARCH=arm64
go build -ldflags="%LDFLAGS%" -o dist\%APP_NAME%-darwin-arm64 .
if %errorlevel% neq 0 (
    echo ❌ Failed to build for darwin/arm64
    exit /b 1
)
echo ✅ Built: dist\%APP_NAME%-darwin-arm64

echo.
echo 🎉 Build completed successfully!
echo 📁 Binaries are in the 'dist' directory:
dir dist\

REM Build for current platform (convenience)
echo.
echo Building for current platform...
go build -ldflags="%LDFLAGS%" -o %APP_NAME%.exe .
echo ✅ Built: %APP_NAME%.exe
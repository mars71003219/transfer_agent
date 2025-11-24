@echo off
echo ========================================
echo Building SatLogAgent with IOPS Icon
echo ========================================
echo.

REM Clean previous build
if exist satlogagent.exe (
    echo Removing previous build...
    del satlogagent.exe
)

echo Tidying dependencies...
go mod tidy

if %errorlevel% neq 0 (
    echo Failed to tidy dependencies
    exit /b %errorlevel%
)

echo.
echo Compiling with:
echo - CGO_ENABLED=1 (SQLite support)
echo - IOPS logo icon embedded
echo - Windows GUI mode (no console)
echo.

set CGO_ENABLED=1
set GOOS=windows
set GOARCH=amd64

go build -ldflags="-s -w -H=windowsgui" -o satlogagent.exe ./cmd/satlogagent

if %errorlevel% neq 0 (
    echo.
    echo Build failed!
    exit /b %errorlevel%
)

echo.
echo ========================================
echo Build Successful!
echo ========================================
dir satlogagent.exe | findstr "satlogagent.exe"
echo.
echo Features included:
echo - IOPS logo as application icon
echo - System tray with IOPS logo
echo - SQLite database support
echo - FTPS/SFTP protocols
echo - Web-based configuration UI
echo ========================================

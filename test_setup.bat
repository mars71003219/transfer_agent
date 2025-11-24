@echo off
echo Setting up test environment...

REM Create watch directory
if not exist "watch" mkdir watch
echo Created watch directory

REM Create test files of various sizes
echo Creating test files...

REM Small text file
echo This is a test log file > watch\test_small.log
echo Line 2 >> watch\test_small.log
echo Line 3 >> watch\test_small.log
echo Created: test_small.log (small)

REM Medium file (100KB)
python -c "print('X' * 100000)" > watch\test_medium.dat 2>nul
if %errorlevel% equ 0 (
    echo Created: test_medium.dat (100KB)
) else (
    echo Medium: 100KB test file > watch\test_medium.dat
    for /L %%i in (1,1,1000) do echo This is line %%i with some padding text to make it larger >> watch\test_medium.dat
    echo Created: test_medium.dat (fallback method)
)

REM Large file (1MB)
echo Creating large file...
fsutil file createnew watch\test_large.dat 1048576 >nul 2>&1
if %errorlevel% equ 0 (
    echo Created: test_large.dat (1MB)
) else (
    echo Large file placeholder > watch\test_large.dat
    echo Created: test_large.dat (placeholder)
)

REM Text file for compression test
echo Creating compressible text file...
for /L %%i in (1,1,500) do echo This is a repeating line of text that should compress very well number %%i >> watch\test_compress.txt
echo Created: test_compress.txt (compressible)

REM Multiple small files
for /L %%i in (1,1,5) do (
    echo Test file %%i > watch\small_%%i.log
    echo This file tests parallel transfer > watch\small_%%i.log
    echo File number: %%i >> watch\small_%%i.log
)
echo Created: 5 small files for parallel transfer test

echo.
echo Test environment ready!
echo.
echo Watch folder contains:
dir watch /b

echo.
echo To test the application:
echo 1. Run: satlogagent.exe
echo 2. Check system tray for the icon
echo 3. Click "Open Settings" from tray menu
echo 4. Login with admin/admin
echo 5. Configure a test server or monitor logs
echo.
pause

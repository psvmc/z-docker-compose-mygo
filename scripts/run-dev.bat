@echo off
rem ASCII-only batch file to avoid cmd.exe ANSI byte-offset parsing issues.
chcp 65001 >nul
setlocal EnableExtensions
cd /d "%~dp0.."

if not defined GOTOOLCHAIN set "GOTOOLCHAIN=auto"
echo Starting Compose Studio in MyGo dev mode (go tool mygo dev)...
echo UTF-8 code page 65001 is enabled for clean Chinese logs and UI.
go tool mygo dev %*
set "DEV_EXIT=%ERRORLEVEL%"

if not "%DEV_EXIT%"=="0" (
    echo [INFO] Dev process exited with code %DEV_EXIT%.
    exit /b %DEV_EXIT%
)
endlocal
exit /b 0

@echo off
rem Keep this batch file ASCII-only: cmd.exe parses .bat files using the system ANSI
rem code page regardless of chcp. UTF-8 Chinese literals would shift byte offsets.
chcp 65001 >nul
setlocal EnableExtensions
cd /d "%~dp0.."

if not defined GOTOOLCHAIN set "GOTOOLCHAIN=auto"
if not defined BUILD_PLATFORMS set "BUILD_PLATFORMS=windows/amd64,darwin/universal,linux/amd64"
if not defined MYGO_UPDATER_PRIVATE_KEY if exist "mygo-update.key" (
    for /f "usebackq delims=" %%k in ("mygo-update.key") do set "MYGO_UPDATER_PRIVATE_KEY=%%k"
)

echo ============================================================
echo   Compose Studio - Release Build (MyGo Native UI)
echo   Output directory: dist (mygo.json out)
echo   Default targets : %BUILD_PLATFORMS%
echo   NSIS installer  : per-user, no admin, reuses previous path
echo ============================================================

if "%~1"=="" (
    echo Running: go tool mygo build -platform "%BUILD_PLATFORMS%"
    go tool mygo build -platform "%BUILD_PLATFORMS%"
) else (
    echo Running with custom arguments: go tool mygo build %*
    go tool mygo build %*
)
set "BUILD_EXIT=%ERRORLEVEL%"

if not "%BUILD_EXIT%"=="0" (
    echo.
    echo [FAILED] Build exited with code %BUILD_EXIT%. See logs above.
    exit /b %BUILD_EXIT%
)

if not exist "dist" (
    echo [FAILED] dist directory not found. Check out in mygo.json.
    exit /b 1
)

echo.
echo [OK] Build succeeded. Artifacts are under dist platform subfolders.
echo Note: macOS .dmg images are generated on macOS runners (skipped on Windows).
exit /b 0

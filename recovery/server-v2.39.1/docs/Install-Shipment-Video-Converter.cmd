@echo off
where winget >nul 2>&1
if errorlevel 1 (
  echo Windows App Installer is required to run setup.
  echo Alternatively, place a trusted FFmpeg build with libx264 next to the Alpha server executable.
  pause
  exit /b 1
)
winget install --id Gyan.FFmpeg --exact --source winget --accept-source-agreements --accept-package-agreements
if errorlevel 1 (
  echo FFmpeg setup did not complete. Follow the WinGet message above.
  pause
  exit /b 1
)
echo FFmpeg setup complete. Reopen the Alpha server and refresh the shipment page.
pause

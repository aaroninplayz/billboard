@echo off
cd /d "%~dp0"
set PORT=:8095
set BASE_URL=http://localhost:8095
echo Starting The Billboard on http://localhost:8095 ...
start "" "http://localhost:8095"
"%~dp0bin\portal.exe"
pause

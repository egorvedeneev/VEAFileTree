@echo off
chcp 65001 >nul
cd /d "%~dp0\.."
call build-agent-windows.bat

@echo off
chcp 65001 >nul
setlocal EnableExtensions

cd /d "%~dp0"

where go >nul 2>&1
if errorlevel 1 (
  echo [ОШИБКА] Go не установлен.
  echo Скачайте и установите: https://go.dev/dl/
  echo После установки перезапустите командную строку.
  pause
  exit /b 1
)

if not exist "agent\go.mod" (
  echo [ОШИБКА] Не найдена папка agent\
  echo Запустите этот скрипт из каталога VEAFileTree.
  pause
  exit /b 1
)

if not exist "dist" mkdir dist

echo.
echo VEAPathTree — сборка агента для Windows...
echo.

pushd agent
go mod tidy
if errorlevel 1 goto :fail

go build -ldflags="-s -w" -o "..\dist\pathtree-agent-windows-amd64.exe" .
if errorlevel 1 goto :fail
popd

echo.
echo Готово: dist\pathtree-agent-windows-amd64.exe
echo.
echo Запуск:
echo   dist\pathtree-agent-windows-amd64.exe
echo.
echo Конфиг: dist\pathtree-agent.json
echo.
pause
exit /b 0

:fail
popd 2>nul
echo.
echo [ОШИБКА] Сборка не удалась.
pause
exit /b 1

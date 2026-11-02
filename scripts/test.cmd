@echo off
REM Windows entry for the semi-auto test flow.
REM User 2026-10-25: "mutmut, survival-agent verdict; default is report error."
REM
REM Usage:
REM   scripts\test.cmd        unit + fuzz only (native Windows)
REM   scripts\test.cmd mut    full suite (forward to WSL)

setlocal
cd /d "%~dp0.."

if /i "%~1"=="mut" goto mut

echo ==== pytest + fuzz ====
uv run pytest -q
exit /b %errorlevel%

:mut
echo ==== forward to WSL (mutmut has no native Windows support) ====
wsl -d Ubuntu-24.04 -- bash scripts/run_mutation.sh
exit /b %errorlevel%

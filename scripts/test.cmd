@echo off
REM 半自动测试流程的 Windows 入口。
REM 用户 2026-10-25："mutmut，survival agent 裁决，默认是报错。"
REM
REM 用法：
REM   scripts\test.cmd        仅单元 + fuzz（Windows 原生）
REM   scripts\test.cmd mut    三件全套（转发到 WSL）

setlocal
cd /d "%~dp0.."

if /i "%~1"=="mut" goto mut

echo ==== pytest + fuzz ====
uv run pytest -q
exit /b %errorlevel%

:mut
echo ==== 转发到 WSL（mutmut 不支持原生 Windows） ====
wsl -d Ubuntu-24.04 -- bash scripts/run_mutation.sh
exit /b %errorlevel%

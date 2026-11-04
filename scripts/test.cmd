@echo off
REM Windows 入口：三大件（fuzz / 环复杂度 / 变异）+ 死代码 + 覆盖率。
REM
REM 用户 2026-10-25："mutmut，survival agent 裁决，默认是报错。"
REM 用户 2026-11-04："测试标准流程要使用 fuzz 和 mut，环复杂度保证所有圈覆盖。
REM                 以及最好使用成熟测试工具而不是纯粹自己写案例。"
REM
REM 用法：
REM   scripts\test.cmd          单元 + 属性测试（原生 Windows）
REM   scripts\test.cmd dead     死代码（vulture）
REM   scripts\test.cmd cc       环复杂度（radon）
REM   scripts\test.cmd cov      覆盖率（pytest-cov）
REM   scripts\test.cmd mut      变异（转发到 WSL：mutmut 不支持原生 Windows）

setlocal
cd /d "%~dp0.."

if /i "%~1"=="mut" goto mut
if /i "%~1"=="dead" goto dead
if /i "%~1"=="cc" goto cc
if /i "%~1"=="cov" goto cov

echo ==== pytest（单元 + hypothesis 属性）====
.venv\Scripts\python.exe -m pytest -q
exit /b %errorlevel%

:dead
echo ==== vulture（死代码；80%% 置信度以上才算）====
.venv\Scripts\python.exe -m vulture src/reassay --min-confidence 80
exit /b %errorlevel%

:cc
echo ==== radon（环复杂度；排序用，不是判决）====
.venv\Scripts\python.exe -m radon cc src -s -a
exit /b %errorlevel%

:cov
echo ==== pytest-cov ====
.venv\Scripts\python.exe -m pytest -q --cov=reassay --cov-report=term-missing
exit /b %errorlevel%

:mut
echo ==== 转发到 WSL（mutmut 无原生 Windows 支持）====
wsl -d Ubuntu-24.04 -- bash scripts/mutate.sh
exit /b %errorlevel%

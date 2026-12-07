#Requires -Version 7.0
param(
  [switch]$Full,
  [switch]$Fast,
  [switch]$FuzzLong,
  [switch]$MutateLong,
  [string]$ReportDir = ''
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

$repo = Split-Path -Parent $PSScriptRoot
$gateArgs = @{}

if ($Full) { $gateArgs.Full = $true }
if ($Fast) { $gateArgs.Fast = $true }
if ($FuzzLong) { $gateArgs.FuzzLong = $true }
if ($MutateLong) { $gateArgs.MutateLong = $true }
if ($ReportDir) { $gateArgs.ReportDir = $ReportDir }

& (Join-Path $repo 'scripts/run_gates.ps1') @gateArgs
$code = if ($null -eq $global:LASTEXITCODE) { 0 } else { [int]$global:LASTEXITCODE }
if ($code -ne 0) { exit $code }

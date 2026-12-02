# register_nightly.ps1 — style.md §7: scheduled gate execution independent of CI.
# Registers: nightly full gates at 03:30, weekly long fuzz Sunday 04:30. Run once as the repo owner.
# Reports land in reports/gates/<date>[/summary.txt + per-gate logs].
$root = Split-Path $PSScriptRoot -Parent

$nightlyAction = New-ScheduledTaskAction -Execute "powershell.exe" -Argument @"
-NoProfile -ExecutionPolicy Bypass -Command "
`$d = Join-Path '$root\reports\gates' (Get-Date -Format yyyy-MM-dd);
New-Item -ItemType Directory -Force `$d | Out-Null;
& '$root\scripts\run_gates.ps1' -Full -ReportDir `$d *>&1 | Out-File (Join-Path `$d 'full.log')"
"@

$weeklyAction = New-ScheduledTaskAction -Execute "powershell.exe" -Argument @"
-NoProfile -ExecutionPolicy Bypass -Command "
`$d = Join-Path '$root\reports\gates' ((Get-Date -Format yyyy-MM-dd) + '-fuzzlong');
New-Item -ItemType Directory -Force `$d | Out-Null;
& '$root\scripts\run_gates.ps1' -FuzzLong -ReportDir `$d *>&1 | Out-File (Join-Path `$d 'fuzzlong.log')"
"@

Register-ScheduledTask -TaskName "ReAssay-Gates-Nightly" -Action $nightlyAction `
  -Trigger (New-ScheduledTaskTrigger -Daily -At 03:30) -Description "ReAssay full quality gates (style.md §7)" -Force | Out-Null
Register-ScheduledTask -TaskName "ReAssay-Gates-WeeklyFuzz" -Action $weeklyAction `
  -Trigger (New-ScheduledTaskTrigger -Weekly -DaysOfWeek Sunday -At 04:30) -Description "ReAssay weekly 10min fuzz sweep" -Force | Out-Null

Write-Host "Registered: ReAssay-Gates-Nightly (03:30 daily), ReAssay-Gates-WeeklyFuzz (Sun 04:30)."
Write-Host "A red report in reports/gates/ is a P2 bug next morning (style.md §7)."

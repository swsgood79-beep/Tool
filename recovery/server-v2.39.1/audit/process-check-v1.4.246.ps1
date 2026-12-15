$ErrorActionPreference='Stop'
$report=[ordered]@{connected=$true}
$sqlScript=[IO.File]::ReadAllText("$pwd/erp-process-parts.ps1")
[void][scriptblock]::Create(([IO.File]::ReadAllText("$pwd/erp-db-probe.ps1")).Replace('# CERTIFICATE_SCRIPT',$sqlScript))
$test=[Data.DataTable]::new()
1..10|ForEach-Object{[void]$test.Columns.Add("col$_",[string])}
[void]$test.Columns.Add('qty',[decimal])
[void]$test.Columns.Add('robot_qty',[decimal])
[void]$test.Rows.Add('100','TEST','1','MR-TEST','20260101','NO1','1','PART-TEST','센서','',3.5,10)
$mock=[System.Data.SqlClient.SqlCommand]::new()
$mock|Add-Member -MemberType ScriptMethod -Name ExecuteReader -Force -Value {return ,$test.CreateDataReader()}
$conn=New-Object psobject
$conn|Add-Member -MemberType ScriptMethod -Name CreateCommand -Value {return $mock}
$CertificateOrder='TEST'
. ([scriptblock]::Create($sqlScript))
if($report.process_parts[0].robot_qty -ne '10' -or $report.process_parts.Count -ne 1 -or $report.process_parts[0].qty -ne '3.5' -or $report.process_parts[0].name -ne '센서'){throw 'row mismatch'}
Write-Output 'PASS PowerShell syntax, mock reader, Korean name, decimal quantity, single-row array'

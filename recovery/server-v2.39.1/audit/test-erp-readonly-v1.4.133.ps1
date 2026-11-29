param([string]$Source,[string]$CertificateSource)
$ErrorActionPreference='Stop'
$scriptText=[IO.File]::ReadAllText($Source).Replace('# CERTIFICATE_SCRIPT',[IO.File]::ReadAllText($CertificateSource))
$tokens=$null;$errors=$null
[void][Management.Automation.Language.Parser]::ParseInput($scriptText,[ref]$tokens,[ref]$errors)
if($errors.Count){throw ($errors.Message -join ',')}
foreach($word in @('CREATE EVENT SESSION','ReceiptContract','ReceiptMetadata','ObservationAccess','AccessibleObjectFromWindow')){if($scriptText.Contains($word)){throw ('retired branch remains: '+$word)}}
'PASS: remaining connection/outstanding/purchase-preview/certificate PowerShell parses. Auto-receipt/trace/window-recognition branches absent. No DB or native calls executed.'

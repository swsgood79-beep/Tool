# PC1.4.133 recovery

Latest user request: remove all remaining automatic-receipt related clutter. Removed four admin diagnostic sections (receipt structure, receipt source, SQL observer, UI recognition) plus runtime PowerShell/C#/Go report types/context/jobs/routes and dedicated frontend/test runners. Old observer URLs/input APIs and receipt-only DB modes terminate410 without probe or cleanup side effects.

Keep original INI/settings, read-only DB connection/preview/5-minute query sync, worker/admin item purchase numbers, certificate XLSX export, machining work/actual ERP receipt status/history/permissions. No removal of saved private diagnostics/backups or published releases. Main recovery memo WORK-ERP-READONLY.md; AGENTS latest instruction prevents resuming old automation.

Files: erp_db_probe.go, erp_db_powershell.go, erp-db-probe.ps1, extras/machining.html, new erp-db-check133JS, main/model/machining routing, old diagnostic files deleted. New cleanup tests check410/no probe/no state change/existing fake backups retained/retired output fields ignored. Browser tests exercise connection, preview, JSON download, preserved certificate link and purchase popup at320/390/430/1100 light/dark with synthetic data. Native/company DB not accessed here. Full/race/vet/Windows/source rebuild/public verification recorded alongside.

Next: PC update133 then refresh current page. No automatic receipt/native helper testing remains. PUBLIC-PC-v1.4.133.json records release verification. Earlier work history retained in Git, no runtime automation to resume.

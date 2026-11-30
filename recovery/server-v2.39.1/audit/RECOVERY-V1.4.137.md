# PC137 recovery

Approved by user: enhance robot code heading in outstanding popup for dark and light themes, matching preview but OMIT the small Korean robot-code label; actual code only. Work branch work-pc-v1.4.137, base public136 afe16e1. Preserve compact content-fit/nonsticky table, fixed header/search, role-specific PO visibility, read-only ERP and135 updater improvements; all saved data/accounts/settings/APK/prior releases preserved.

Implemented CSS137 heading block with theme-aware pale blue/deep teal backgrounds, strong blue/light cyan code, thin outline and4px left accent, bold17-20px type and full mobile wrapping. DOM unchanged (existing h3 contains code only); no extra label or button. Explicit app light/dark takes precedence over OS system setting. New asset URL in order_outstanding_cards.go, release137.

Files: extras/order-outstanding-v1.4.137.css, order_outstanding_cards.go, production.go, outstanding_dialog137_test.go, audit/browser-outstanding-v1.4.137.cjs; release scripts/docs. Browser tests running with synthetic data:16 role/width/theme cases, computed contrast>=4.5, no label children, full wrap/no overflow, explicit OS-vs-app theme override at390 and existing compact-table/search/PO/state-preservation regression. Uploaded screenshot/generated design preview are private and excluded from repo.

Next: inspect actual synthetic light/dark screenshots; fullGo/race/vet/WindowsGUI; checkpoint source/test evidence; immutable137 package and exact archived source rebuild; public updater/download validation before deployment completion claim. No live ERP access or corporate update latency claim.

Final validation passed:16 browser cases106.726s (worker/admin×320/390/430/1100×light/dark), plus explicit app-vs-OS light/dark overrides at390. Actual code-only DOM, no extra label, full wrapping, border/accent, contrast light7.8:1/dark9.78:1, compact nonsticky table/search/PO permission/state preservation verified; actual synthetic screenshots reviewed. FullGo70.662s, related race7.577s, Linux/Windows vet empty, WindowsGUI build pass. Next source/test proof checkpoint, immutable137 packaging and exact-source rebuild, public updater/download verification.

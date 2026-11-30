# PC136 recovery

User: fixed item-name column overlaps when horizontally scrolling; part column has excessive unused width. Branch work-pc-v1.4.136; public base PC135 cb713cd. Preserve original workspace/old release artifacts/data/rights/settings/APK and PC135 update discovery improvements.

Implemented new136 JS/CSS: remove all sticky table columns/PO labels, keep only popup top header fixed. Measure intrinsic item/part/qty/vendor/due widths from actual rendered content, then align all robot tables to same compact measured widths to keep shared horizontal scroll consistent. No900px/min100% table or auto-fill blank part space. Long full values remain visible via horizontal scroll; no truncation. Search recalculates widths for visible rows. Existing worker PO suppression/admin grouping unchanged.

Files: extras/order-outstanding-cards-v1.4.136.js, extras/order-outstanding-v1.4.136.css, order_outstanding_cards.go, production.go, outstanding_dialog136_test.go and audit/browser-outstanding-v1.4.136.cjs. Browser16-case regression running on synthetic rows: compact part width vs measured text, name+part equal scroll displacement/no overlap, header fixed, long data/PO authorization/search/error/zero preservation. Native/ERP operations unchanged. No uploaded company screenshot/data saved.

Next: inspect actual synthetic screenshots, full/race/vet/WindowsGUI, source/test checkpoint push, immutable136 packages and exact source rebuild, public updater/download verification. Do not claim deployment until checked.

Visual QA additionally found legacy four-column percentage TH widths wrapping the short quantity header after compact sizing. Added explicit width:auto/nowrap override for headers; new browser check covers intact quantity heading. Initial content-fit/scroll tests passed through earlier cases; final16-case run pending this header fix.

Final validation passed: Chromium16 cases105.252s on136 assets (worker/admin×320/390/430/1100×light/dark), actual synthetic screenshots reviewed. Compact part cell width minus measured longest text <28px; no forced900px, intact one-line quantity header, item+part both move by identical horizontal scroll amount with no overlap; fixed popup header and per-robot aligned columns, long60 rows/search/error/zero/PO authorization/state preservation pass. FullGo92.638s; related race7.657s; Linux/Windows vet logs empty; final WindowsGUI build pass. Next commit proof then immutable136 package/source rebuild/public verification.

PC136 immutable packages built from774ad13: WindowsZIP162926541b7ee489b996cd3909360691ba574fa88e1c2b7bb415294f4d7e0eff; sourceZIP2f053c221731a49b000a19f09b6042a60e581a4d06567a827b0b2da18cd1ab82. Full archive checksums, exact archived-source WindowsGUI EXE and existing read-only ERP bridge rebuild identical; original57web assets/APK1.0.11 unchanged. Next publish updater136 and verify full public downloads/immutable manifest. No previous release files overwritten.

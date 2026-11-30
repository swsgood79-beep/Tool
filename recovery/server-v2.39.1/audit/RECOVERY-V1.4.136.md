# PC136 recovery

User: fixed item-name column overlaps when horizontally scrolling; part column has excessive unused width. Branch work-pc-v1.4.136; public base PC135 cb713cd. Preserve original workspace/old release artifacts/data/rights/settings/APK and PC135 update discovery improvements.

Implemented new136 JS/CSS: remove all sticky table columns/PO labels, keep only popup top header fixed. Measure intrinsic item/part/qty/vendor/due widths from actual rendered content, then align all robot tables to same compact measured widths to keep shared horizontal scroll consistent. No900px/min100% table or auto-fill blank part space. Long full values remain visible via horizontal scroll; no truncation. Search recalculates widths for visible rows. Existing worker PO suppression/admin grouping unchanged.

Files: extras/order-outstanding-cards-v1.4.136.js, extras/order-outstanding-v1.4.136.css, order_outstanding_cards.go, production.go, outstanding_dialog136_test.go and audit/browser-outstanding-v1.4.136.cjs. Browser16-case regression running on synthetic rows: compact part width vs measured text, name+part equal scroll displacement/no overlap, header fixed, long data/PO authorization/search/error/zero preservation. Native/ERP operations unchanged. No uploaded company screenshot/data saved.

Next: inspect actual synthetic screenshots, full/race/vet/WindowsGUI, source/test checkpoint push, immutable136 packages and exact source rebuild, public updater/download verification. Do not claim deployment until checked.

Visual QA additionally found legacy four-column percentage TH widths wrapping the short quantity header after compact sizing. Added explicit width:auto/nowrap override for headers; new browser check covers intact quantity heading. Initial content-fit/scroll tests passed through earlier cases; final16-case run pending this header fix.

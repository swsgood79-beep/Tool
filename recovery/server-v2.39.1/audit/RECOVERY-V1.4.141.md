# PC141 recovery

User approved preview: outstanding due dates 2026-11-24 ->26.11.24 on one line; preserve existing styling (no preview highlight rectangles). Branch work-pc-v1.4.141, base public140710b280. Original workspace/prior releases/data/accounts/rights/settings/APK preserved.

Implemented:141 outstanding JS/CSS, short display for YYYYMMDD and YYYY-MM-DD, semantic time datetime/title retains full ISO year/date; missing/unknown text unchanged. Mobile fit reserves actual rendered short-date width plus cell padding, other columns share remainder; nowrap/tabular numerals prevent date wrapping without shrinking font. Desktop/large-font mode formats same dates; query timestamp unchanged. No ERP query/storage changes. Shared internal overlay history marker140 intentionally retained because Back behavior is unchanged.

Files: extras/order-outstanding-cards-v1.4.141.js, extras/order-outstanding-v1.4.141.css, order_outstanding_cards.go, production.go, talk_mobile141_browser_test.go, audit/browser-talk-mobile-v1.4.141.cjs.24 role/width/theme browser cases running with both raw date formats, year rollover/unknown values, exact one-line/cell-boundary/ISO attributes, plus existing fit/wide/Back/like and3 no-JS fallback regression. Only synthetic data/screens in repo; user screenshot/generated preview private.

Next inspect actual date screenshots; fullGo/race/vet/WindowsGUI; source/test checkpoint; immutable141 packaging/exact source rebuild; public updater and complete-download verification before deployment claim. Use existing PC update, APK1.0.11 unchanged. Actual Android gestures/corporate discovery speed not claimed measured.

Initial date browser suite141.144s passed all24 roles/sizes/themes plus3 fallback checks, and fullGo84.506s passed. Added width-only ResizeObserver reflow: date uses measured pixels, so viewport changes within the mobile breakpoint must recompute remaining columns rather than retain old widths. New390→320→390 assertion checks dates still fit without overflow; no data/server calls. Final browser rerun and WindowsGUI rebuild pending this responsive-only fix; backend Go unchanged.

# Reference

* [Authorization inventory](authz-inventory.md) - All paths are relative to the repository root.
* [Audit: the overview dashboards against the console (prompt 8, step 1)](dashboards-audit.md) - The decisions this audit asks for are in adr-overviews.md.
* [Vercel Web Interface Guidelines review: app.js + config.js](design-audit-app-config.md) - Scope: internal/web/assets/app.js (2361 lines), internal/web/assets/config.js (2726 lines), read in full.
* [Vercel Web Interface Guidelines review: CSS and HTML shell](design-audit-css-html.md) - Scope: internal/web/assets/{app.css, config.css, shell.css, table.css, index.html, login.html}.
* [Vercel Web Interface Guidelines review: console JS (excluding app.js, config.js, vendor/)](design-audit-js.md) - Scope: internal/web/assets/{activity,chart,charts,convert,dashboard,diagnose,empty,feedback,infra,logs,nav,overview,rules,scans,sheet,shell,table,topology,wizards}.js.
* [Screenshots: every page and SideSheet kind (baseline a858fbf)](design-audit-screenshots.md) - 1,652 screenshots at 1440, 1100 and 390 px in light and dark: every sidebar entry and tab, the login page, the palette, the 8 wizards, and the side sheet of all 74 kinds in view and edit state.
* [Audit: the console against the Testudo Console Design System](design-audit.md) - Phase 0 of prompt 7, written 2026-11-23 against a858fbf.
* [External data objects: audit](external-data-audit.md) - Scope: every piece of data Testudo takes from outside and lets operators assign or read: threat lists, countries, regions, networks (AS), cloud and service ranges, DNS categories, IPS rule sources, URL tables, and the compiled-in…
* [Flow byte and packet counters: audit](flow-counters-audit.md) - Reported defect: byte and packet counters of flows are wrong or missing.
* [Gap analysis: current state vs target appliance](gap-analysis.md) - Effort is rough engineering time for one experienced engineer, including tests and documentation.
* [Audit: network access control with FreeRADIUS 3.2 (prompt 13, step 1)](nac-audit.md) - Audit: network access control with FreeRADIUS 3.2 (prompt 13, step 1).
* [Audit: network device views (prompt 9, step 1)](network-devices-audit.md) - The brief describes only internal/discovery/snmp.go and passive LLDP.
* [Topology: the build against the drafts (prompt 12, step 1)](topology-gap.md) - Both draw with Cytoscape (vendored 3.30.2, MIT), used by nothing else.
* [Topology: performance profile and drawing against the drafts (r14 audit)](topology-performance-profile.md) - --topology-fixtures; each also carries the Logical draft's model):
* [Web console audit](webui-audit.md) - Audit of the console as of commit 43a7c8e (the look of webui.md applied), before the table, live-view and dashboard work.
* [Web UI defects: audit (r14)](webui-defects.md) - Reported: when live data arrives, a page jumps back to its first sub-tab.

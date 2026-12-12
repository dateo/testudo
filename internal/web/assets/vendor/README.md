# Vendored front-end libraries

Pinned copies, embedded into the binary and served from `/static/vendor/`.
The console loads nothing from a CDN: it works on isolated networks, the
Content-Security-Policy can stay `script-src 'self'`, and an upstream
compromise cannot reach a host that manages its own firewall.

app.js loads them on demand (`loadLib`), in the order index.html lists them.

| File | Package | Version | Licence | Used for |
| ---- | ------- | ------- | ------- | -------- |
| d3-array.min.js | d3-array | 3.2.4 | ISC | d3-sankey dependency |
| d3-path.min.js | d3-path | 3.1.0 | ISC | d3-shape dependency |
| d3-shape.min.js | d3-shape | 3.2.0 | ISC | `sankeyLinkHorizontal` |
| d3-selection.min.js | d3-selection | 3.0.0 | ISC | `d3.select` in the Sankey |
| d3-sankey.min.js | d3-sankey | 0.12.3 | BSD-3-Clause | Flows Sankey layout |
| qrcode.js | qrcode-generator | 1.4.4 | MIT (header) | TOTP and WireGuard QR codes |
| cytoscape.min.js | cytoscape | 3.30.2 | MIT (`LICENSE-cytoscape.txt`) | Topology graph (ADR 0005) |
| uPlot.iife.min.js, uPlot.min.css | uplot | 1.6.31 | MIT (`LICENSE-uplot.txt`) | Live time series (ADR 0005) |
| lucide/sprite.svg | lucide-static | 1.70.0 (`icons/*.svg`, only the names in `lucide/icons.txt`, built by `scripts/lucide-sprite.mjs`) | ISC (`lucide/LICENSE`) | Every interface icon (docs/design, Iconography) |
| guacamole-common.js | guacamole-common-js (Apache Guacamole) | 1.6.0 (the modules of `guacamole-client-1.6.0.tar.gz`, Namespace.js first, unmodified; `scripts/vendor/guacamole-common-js.sh`, SHA-256 pinned) | Apache-2.0 (`LICENSE-guacamole-common-js.txt`) | The session page's remote screen, input, clipboard and recording player (ADR 0046) |
| table-core.min.js | @tanstack/table-core | 8.21.3 (`build/umd/index.production.js`, unmodified) | MIT (`LICENSE-table-core.txt`) | Row models of every console table: sort, filter, facets, selection, column state (ADR 0006) |

Fonts in `../fonts/` are the design guide's files (`docs/design/fonts/`):
IBM Plex Sans as the Fontsource variable font (`@fontsource-variable/ibm-plex-sans`,
Latin, Latin Extended and italic) and IBM Plex Mono 400 and 500
(`@fontsource/ibm-plex-mono`), SIL Open Font License 1.1 (`LICENSE-ibm-plex.txt`).

Fetched from `https://cdn.jsdelivr.net/npm/<package>@<version>/…`; cytoscape,
uplot, table-core from the npm registry's tarballs, checked against the registry's
sha512 integrity. To update,
replace the file, update this table, and rebuild: asset URLs carry a content
hash, so browsers pick up the new file on the next page load.

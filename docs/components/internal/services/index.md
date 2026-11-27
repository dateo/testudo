# Component

* [internal/services/ianagen](ianagen.md) - Command ianagen reads the IANA Service Name and Transport Protocol Port Number Registry (CSV) and writes the compact table the services package embeds: one line per TCP or UDP assignment with a name, as "proto<TAB>from<TAB>to<TAB>name<TAB>description", gzipped, with a header naming the source, the time it was read and its terms.

// Package units formats traffic the one way Testudo shows it (ADR flow
// counters C6, QC1): volumes in bytes and rates in bits per second, both
// with decimal prefixes (kB, MB, GB; kbit/s, Mbit/s, Gbit/s). The browser's
// formatter (assets/table.js TQ.bytes and TQ.bits) is the same.
package units

import (
	"strconv"
)

var (
	byteUnits = []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	bitUnits  = []string{"bit/s", "kbit/s", "Mbit/s", "Gbit/s", "Tbit/s"}
)

func scaled(v float64, units []string) string {
	i := 0
	for v >= 1000 && i < len(units)-1 {
		v /= 1000
		i++
	}
	if i == 0 {
		return strconv.FormatFloat(v, 'f', 0, 64) + " " + units[0]
	}
	digits := 1
	if v >= 100 {
		digits = 0
	}
	return strconv.FormatFloat(v, 'f', digits, 64) + " " + units[i]
}

// Bytes formats a volume: 1536 is "1.5 kB".
func Bytes(n uint64) string { return scaled(float64(n), byteUnits) }

// Bits formats a rate in bits per second: 2500000 is "2.5 Mbit/s".
func Bits(bps float64) string { return scaled(bps, bitUnits) }

package intel

import (
	"encoding/binary"
	"math/bits"
	"net/netip"
)

// u128 is an address as a number: IPv4 in the low 32 bits.
type u128 struct{ hi, lo uint64 }

func toU128(a netip.Addr) u128 {
	b := a.As16()
	if a.Is4() {
		return u128{0, uint64(binary.BigEndian.Uint32(b[12:]))}
	}
	return u128{binary.BigEndian.Uint64(b[:8]), binary.BigEndian.Uint64(b[8:])}
}

func fromU128(v u128, v4 bool) netip.Addr {
	if v4 {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(v.lo))
		return netip.AddrFrom4(b)
	}
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], v.hi)
	binary.BigEndian.PutUint64(b[8:], v.lo)
	return netip.AddrFrom16(b)
}

func (a u128) less(b u128) bool { return a.hi < b.hi || a.hi == b.hi && a.lo < b.lo }

func (a u128) add1() (u128, bool) {
	lo, c := bits.Add64(a.lo, 1, 0)
	hi, c2 := bits.Add64(a.hi, 0, c)
	return u128{hi, lo}, c2 != 0
}

// trailingZeros of the number, at most width.
func (a u128) trailingZeros(width int) int {
	n := 64 + bits.TrailingZeros64(a.hi)
	if a.lo != 0 {
		n = bits.TrailingZeros64(a.lo)
	}
	return min(n, width)
}

// lastOf is the last address of the block of size 2^k starting at a.
func (a u128) lastOf(k int) u128 {
	if k >= 128 {
		return u128{^uint64(0), ^uint64(0)}
	}
	if k >= 64 {
		return u128{a.hi | (1<<(k-64) - 1), ^uint64(0)}
	}
	return u128{a.hi, a.lo | (1<<k - 1)}
}

// RangePrefixes covers the addresses from lo to hi (both included, the
// same family) with the fewest prefixes.
func RangePrefixes(lo, hi netip.Addr) []netip.Prefix {
	lo, hi = lo.Unmap(), hi.Unmap()
	if lo.Is4() != hi.Is4() || hi.Less(lo) {
		return nil
	}
	width := 128
	if lo.Is4() {
		width = 32
	}
	cur, end := toU128(lo), toU128(hi)
	var out []netip.Prefix
	for {
		k := cur.trailingZeros(width)
		for k > 0 && end.less(cur.lastOf(k)) {
			k--
		}
		out = append(out, netip.PrefixFrom(fromU128(cur, width == 32), width-k))
		last := cur.lastOf(k)
		if last == end {
			return out
		}
		next, overflow := last.add1()
		if overflow {
			return out
		}
		cur = next
	}
}

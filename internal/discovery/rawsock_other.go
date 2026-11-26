//go:build !linux

package discovery

func hasNetRaw() bool { return false }

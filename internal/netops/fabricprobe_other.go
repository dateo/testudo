//go:build !linux

package netops

import "errors"

func sendProbe(FabricProbe) error { return errors.New("probe: only on Linux") }

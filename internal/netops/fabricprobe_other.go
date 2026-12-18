//go:build !linux

package netops

import "errors"

func sendProbe(FabricProbe) error { return errors.New("probe: only on Linux") }

func setFabricEndpointDirect(FabricEndpoint) error { return errors.New("endpoint: only on Linux") }

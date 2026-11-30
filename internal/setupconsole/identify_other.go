//go:build !linux

package setupconsole

import "errors"

// Identify blinks a port's LEDs; Linux only.
func Identify(dev string, seconds int) error { return errors.New("blinking a port needs Linux") }

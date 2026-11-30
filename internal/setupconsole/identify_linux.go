package setupconsole

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// ethtoolPhysID is ETHTOOL_PHYS_ID: blink the port's LEDs.
const ethtoolPhysID = 0x1c

type ethtoolValue struct{ cmd, data uint32 }

// ifreqData is struct ifreq with ifr_data: the pointer field keeps the
// value alive and in place for the call.
type ifreqData struct {
	name [unix.IFNAMSIZ]byte
	data unsafe.Pointer
	_    [24 - unsafe.Sizeof(uintptr(0))]byte
}

// Identify blinks a port's LEDs for seconds, as `ethtool --identify`
// does; it returns when the blinking ends. Root only.
func Identify(dev string, seconds int) error {
	if len(dev) >= unix.IFNAMSIZ {
		return fmt.Errorf("%s: not a device name", dev)
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	v := &ethtoolValue{cmd: ethtoolPhysID, data: uint32(seconds)}
	var ifr ifreqData
	copy(ifr.name[:], dev)
	ifr.data = unsafe.Pointer(v)
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), unix.SIOCETHTOOL, uintptr(unsafe.Pointer(&ifr)))
	runtime.KeepAlive(v)
	if errno != 0 {
		return fmt.Errorf("%s cannot blink: %w", dev, errno)
	}
	return nil
}

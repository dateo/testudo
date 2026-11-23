package capture

import (
	"io"
	"sync/atomic"
	"time"

	"github.com/google/gopacket"
	"golang.org/x/sys/unix"
)

// fdSource reads frames from an AF_PACKET socket that someone else opened:
// the privileged helper, for an engine that holds no CAP_NET_RAW. It is a
// gopacket.PacketDataSource.
//
// A read waits at most half a second (SO_RCVTIMEO) and says EAGAIN then, on
// which gopacket reads again; that is when a Close is noticed. The socket
// is closed by the reader, not by Close: a socket closed under a blocked
// read does not wake it, and its number could be another socket's by the
// time the read starts again.
type fdSource struct {
	fd     int
	buf    []byte
	closed atomic.Bool
	done   atomic.Bool
}

func newFDSource(fd int) (*fdSource, error) {
	tv := unix.NsecToTimeval((500 * time.Millisecond).Nanoseconds())
	if err := unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return &fdSource{fd: fd, buf: make([]byte, 65536)}, nil
}

// ReadPacketData returns one frame, a copy the caller owns.
func (s *fdSource) ReadPacketData() ([]byte, gopacket.CaptureInfo, error) {
	for {
		if s.closed.Load() {
			if s.done.CompareAndSwap(false, true) {
				unix.Close(s.fd)
			}
			return nil, gopacket.CaptureInfo{}, io.EOF
		}
		n, _, err := unix.Recvfrom(s.fd, s.buf, 0)
		switch {
		case err == unix.EAGAIN || err == unix.EINTR:
			continue
		case err != nil:
			return nil, gopacket.CaptureInfo{}, err
		case n <= 0:
			continue
		}
		data := make([]byte, n)
		copy(data, s.buf[:n])
		return data, gopacket.CaptureInfo{Timestamp: time.Now(), CaptureLength: n, Length: n}, nil
	}
}

// Close stops the source; the reader closes the socket on its next turn.
func (s *fdSource) Close() { s.closed.Store(true) }

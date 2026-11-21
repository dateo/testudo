package ips

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"
)

// Event is one line of Suricata's eve.json, as far as the appliance reads
// it: alerts and drops, and what names an application.
type Event struct {
	Time     time.Time
	Type     string // alert, drop, tls, http, ssh
	Src, Dst string
	SrcPort  int
	DstPort  int
	Proto    string // tcp, udp, icmp
	App      string // the application protocol Suricata recognised
	// Host is the TLS server name or the HTTP host.
	Host  string
	Alert *Alert
}

// Alert is what a rule said.
type Alert struct {
	// Action is allowed or blocked.
	Action    string `json:"action"`
	SID       uint64 `json:"signature_id"`
	Signature string `json:"signature"`
	Category  string `json:"category"`
	Severity  int    `json:"severity"`
}

type eveLine struct {
	Timestamp string `json:"timestamp"`
	EventType string `json:"event_type"`
	SrcIP     string `json:"src_ip"`
	SrcPort   int    `json:"src_port"`
	DestIP    string `json:"dest_ip"`
	DestPort  int    `json:"dest_port"`
	Proto     string `json:"proto"`
	AppProto  string `json:"app_proto"`
	Alert     *Alert `json:"alert"`
	TLS       *struct {
		SNI string `json:"sni"`
	} `json:"tls"`
	HTTP *struct {
		Hostname string `json:"hostname"`
	} `json:"http"`
}

// Eve follows eve.json from where it last read; a file that was cut
// short or replaced is read from its start.
type Eve struct {
	Path string
	// Max bounds one read, so a burst does not take the memory.
	Max int64

	off int64
	ino uint64
}

// Read calls fn for each new event and reports the file's size.
func (e *Eve) Read(fn func(Event)) (int64, error) {
	f, err := os.Open(e.Path)
	if os.IsNotExist(err) {
		e.off = 0
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}
	if ino := inode(fi); ino != e.ino || fi.Size() < e.off {
		e.ino, e.off = ino, 0
	}
	if _, err := f.Seek(e.off, io.SeekStart); err != nil {
		return 0, err
	}
	max := e.Max
	if max == 0 {
		max = 16 << 20
	}
	rd := bufio.NewReaderSize(io.LimitReader(f, max), 64<<10)
	for {
		line, err := rd.ReadBytes('\n')
		if len(line) == 0 || line[len(line)-1] != '\n' {
			break // a line Suricata is still writing, or the end
		}
		e.off += int64(len(line))
		var l eveLine
		if json.Unmarshal(line, &l) == nil {
			if ev, ok := l.event(); ok {
				fn(ev)
			}
		}
		if err != nil {
			break
		}
	}
	return fi.Size(), nil
}

func (l eveLine) event() (Event, bool) {
	ev := Event{Type: l.EventType, Src: l.SrcIP, Dst: l.DestIP, SrcPort: l.SrcPort, DstPort: l.DestPort,
		Proto: strings.ToLower(l.Proto), App: l.AppProto, Alert: l.Alert}
	ev.Time, _ = time.Parse("2006-01-02T15:04:05.999999-0700", l.Timestamp)
	switch l.EventType {
	case "alert", "drop":
		if l.Alert == nil {
			return Event{}, false
		}
	case "tls":
		ev.App = "tls"
		if l.TLS != nil {
			ev.Host = l.TLS.SNI
		}
	case "http":
		ev.App = "http"
		if l.HTTP != nil {
			ev.Host = l.HTTP.Hostname
		}
	case "ssh":
		ev.App = "ssh"
	default:
		return Event{}, false
	}
	return ev, true
}

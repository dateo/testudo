package engine

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/noahzmr/testudo/internal/tsdb"
)

// hostResources are the appliance's own CPU, memory and storage use, for
// the Health overview: read from /proc and statfs, pure Go. CPU is the
// share of non-idle time since the last round.
type hostResources struct {
	lastBusy, lastTotal uint64
}

func (h *hostResources) samples(storage string) []tsdb.Sample {
	var out []tsdb.Sample
	if busy, total, ok := cpuTimes(); ok {
		if h.lastTotal > 0 && total > h.lastTotal {
			out = append(out, tsdb.Sample{Name: "host_cpu_pct", Value: 100 * float64(busy-h.lastBusy) / float64(total-h.lastTotal)})
		}
		h.lastBusy, h.lastTotal = busy, total
	}
	if used, ok := memUsedPct(); ok {
		out = append(out, tsdb.Sample{Name: "host_mem_pct", Value: used})
	}
	if storage != "" {
		var st syscall.Statfs_t
		if syscall.Statfs(storage, &st) == nil && st.Blocks > 0 {
			out = append(out, tsdb.Sample{Name: "host_disk_pct", Value: 100 * float64(st.Blocks-st.Bavail) / float64(st.Blocks)})
		}
	}
	return out
}

// cpuTimes sums the first line of /proc/stat: busy and total jiffies.
func cpuTimes() (busy, total uint64, ok bool) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return 0, 0, false
	}
	fields := strings.Fields(sc.Text())
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, false
	}
	var idle uint64
	for i, s := range fields[1:] {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			continue
		}
		total += v
		if i == 3 || i == 4 { // idle, iowait
			idle += v
		}
	}
	return total - idle, total, true
}

// memUsedPct is the share of memory not available to new work.
func memUsedPct() (float64, bool) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	defer f.Close()
	var total, avail float64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, _ := strings.Cut(sc.Text(), ":")
		n, err := strconv.ParseFloat(strings.Fields(v + " 0")[0], 64)
		if err != nil {
			continue
		}
		switch k {
		case "MemTotal":
			total = n
		case "MemAvailable":
			avail = n
		}
	}
	if total == 0 {
		return 0, false
	}
	return 100 * (total - avail) / total, true
}

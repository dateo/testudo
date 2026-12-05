package capture

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A capture with a max size stops when tcpdump opens its second file,
// and that file is removed.
func TestBoundSizeStopsAtTheSecondFile(t *testing.T) {
	m := NewTCPDumpManager(t.TempDir(), "s")
	out := filepath.Join(t.TempDir(), "tcpdump-td-001-x.pcap")
	stopped := make(chan struct{})
	job := &runningJob{pub: TCPDumpJob{ID: "td-001", OutputPath: out, State: "running"}}
	job.cancel = func() {
		close(stopped)
		m.mu.Lock()
		delete(m.jobs, "td-001")
		m.mu.Unlock()
	}
	m.jobs["td-001"] = job
	done := make(chan struct{})
	go func() { m.boundSize("td-001", job, 5*time.Millisecond); close(done) }()

	time.Sleep(30 * time.Millisecond)
	select {
	case <-stopped:
		t.Fatal("stopped before the first file was full")
	default:
	}
	if err := os.WriteFile(out+"1", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("not stopped")
	}
	if !job.full {
		t.Error("not marked full")
	}
	if _, err := os.Stat(out + "1"); !os.IsNotExist(err) {
		t.Errorf("second file kept: %v", err)
	}
}

func TestFinishedOnlyListsEndedCaptures(t *testing.T) {
	m := NewTCPDumpManager(t.TempDir(), "s")
	m.jobs["td-002"] = &runningJob{pub: TCPDumpJob{ID: "td-002", State: "running"}}
	m.history = append(m.history, TCPDumpJob{ID: "td-001", State: "stopped", OutputPath: "/c/tcpdump-td-001.pcap"})
	if j, ok := m.Finished("td-001"); !ok || j.OutputPath == "" {
		t.Errorf("td-001: %+v %v", j, ok)
	}
	if _, ok := m.Finished("td-002"); ok {
		t.Error("a running capture is handed out")
	}
	if _, ok := m.Finished("../x"); ok {
		t.Error("an unknown id is handed out")
	}
}

package web

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/capture"
	"github.com/dateo/testudo/internal/metrics"
	"github.com/dateo/testudo/internal/netops"
)

// readJSON binds the request body to v and writes a 400 on failure.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

// writeOK is the standard no-content success response.
func writeOK(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// writeErr surfaces a domain error as 422 Unprocessable Entity. Reserved
// for "the request was structurally fine but the kernel / netops layer
// refused it" - most operator-relevant errors land here.
func writeErr(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusUnprocessableEntity)
}

// handleBaselineReset clears the learned (target, dow, hour) baseline for every
// real probe target. Write-gated behind "allow netops writes" like the TUI's
// reset action; used when the network legitimately changed (new ISP, moved desk).
func (s *Server) handleBaselineReset(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if !readJSON(w, r, &body) {
		return
	}
	if !s.Engine.Settings().Snapshot().AllowNetopsWrite {
		http.Error(w, "enable \"allow netops writes\" to reset baselines", http.StatusForbidden)
		return
	}
	ctx := context.Background()
	n := 0
	for _, ts := range s.Engine.Aggregator().SnapshotTargets() {
		if metrics.ClassifyTarget(ts.Target) != metrics.TargetICMP {
			continue // baselines exist for ICMP probe hosts only (IPv6 included)
		}
		if err := s.Engine.ResetBaseline(ctx, ts.Target); err == nil {
			n++
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"reset": n})
}

// ---- Capture control ------------------------------------------------

func (s *Server) handleCaptureStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ifaces []string `json:"ifaces"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if err := s.Engine.StartCapture(body.Ifaces); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w)
}

func (s *Server) handleCaptureStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.Engine.StopCapture()
	writeOK(w)
}

func (s *Server) handleCaptureClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.Engine.Flows().Reset()
	writeOK(w)
}

// ---- Firewall controls -----------------------------------------------
// Rules and NAT are model objects. Only the counter reset - a kernel-side
// tweak that is not part of the desired state - stays here.

// handleFirewallResetCounter zeroes a single rule's counter, identified by
// its (family, table, chain, handle) tuple. Reuses the same netops-write
// auth gate as add/del - ResetRuleCounter returns ErrWritesDisabled when
// writes are off, surfaced to the client as a 422.
func (s *Server) handleFirewallResetCounter(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Family string `json:"family"`
		Table  string `json:"table"`
		Chain  string `json:"chain"`
		Handle uint64 `json:"handle"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.netops(r).ResetRuleCounter(b.Family, b.Table, b.Chain, b.Handle); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w)
}

// handleConntrackFlush deletes one conntrack entry by its original tuple.
// Same netops-write gate as every other mutation: FlushConntrack returns
// ErrWritesDisabled when writes are off, surfaced as a 422.
func (s *Server) handleConntrackFlush(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Proto     string `json:"proto"`
		OrigSrc   string `json:"orig_src"`
		OrigDst   string `json:"orig_dst"`
		OrigSport uint16 `json:"orig_sport"`
		OrigDport uint16 `json:"orig_dport"`
		NATed     bool   `json:"natted"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.netops(r).FlushConntrack(netops.ConntrackFlow{
		Proto:     b.Proto,
		OrigSrc:   b.OrigSrc,
		OrigDst:   b.OrigDst,
		OrigSport: b.OrigSport,
		OrigDport: b.OrigDport,
		NATed:     b.NATed,
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w)
}

// ---- TCPDump controls ------------------------------------------------

func (s *Server) handleTCPDumpStart(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Iface       string `json:"iface"`
		Name        string `json:"name"`
		Filter      string `json:"filter"`
		MaxSizeMB   int    `json:"max_size_mb"`
		DurationSec int    `json:"duration_sec"`
		// Filter wizard fields - assembled into BPF if Filter is empty.
		Proto   string `json:"proto"`
		SrcHost string `json:"src_host"`
		DstHost string `json:"dst_host"`
		SrcPort string `json:"src_port"`
		DstPort string `json:"dst_port"`
		Raw     string `json:"raw_filter"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	bpf := strings.TrimSpace(b.Filter)
	if bpf == "" {
		bpf = capture.FilterSpec{
			Proto:     b.Proto,
			SrcHost:   b.SrcHost,
			DstHost:   b.DstHost,
			SrcPort:   b.SrcPort,
			DstPort:   b.DstPort,
			RawAppend: b.Raw,
		}.Build()
	}
	job, err := s.Engine.TCPDump().Start(b.Iface, b.Name, bpf, b.MaxSizeMB,
		time.Duration(b.DurationSec)*time.Second)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"id": job.ID})
}

func (s *Server) handleTCPDumpStop(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.Engine.TCPDump().Stop(b.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w)
}

func (s *Server) handleTCPDumpRemove(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.Engine.TCPDump().Remove(b.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w)
}

// handleTCPDumpDownload hands out a finished capture's file. Packets are
// what the operator could capture themselves: the same right as starting
// a capture, and every download is in the audit log.
func (s *Server) handleTCPDumpDownload(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	id := r.URL.Query().Get("id")
	job, ok := s.Engine.TCPDump().Finished(id)
	if !ok || job.OutputPath == "" {
		http.Error(w, "no finished capture "+strconv.Quote(id), http.StatusNotFound)
		return
	}
	f, err := os.Open(job.OutputPath)
	if err != nil {
		http.Error(w, "the capture's file is gone", http.StatusNotFound)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.Error(w, "the capture's file is gone", http.StatusNotFound)
		return
	}
	user := ""
	if rec != nil {
		user = rec.user
	}
	args, _ := json.Marshal(map[string]any{"id": job.ID, "iface": job.Iface, "filter": job.Filter, "bytes": st.Size()})
	s.Engine.Audit(user, "tcpdump.download", string(args), nil)
	w.Header().Set("Content-Type", "application/vnd.tcpdump.pcap")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(job.OutputPath)}))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// ---- Common write-guard helper --------------------------------------

// requireNetops short-circuits the request when the engine has no live
// netops.Writer (e.g. the binary lacks CAP_NET_ADMIN). Saves every handler
// repeating the same nil-check.
func (s *Server) requireNetops(w http.ResponseWriter, next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		if s.Engine.Netops() == nil {
			writeErr(w, fmt.Errorf("netops not available - process lacks CAP_NET_ADMIN"))
			return
		}
		next(rw, r)
	}
}

package engine

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/logstore"
)

// The node's log store (ADR 0011): logged packets go to traffic, alerts
// to alert, audit rows and configuration changes to audit, the program's
// own log lines to system. The tables of the audit and the alerts stay
// the source of truth for chains and replay; the store is what the Logs
// viewer and the charts read.

// Retention per category, sized for about 8 GB in all.
var logRetention = map[string]struct {
	age   time.Duration
	bytes int64
}{
	"traffic": {14 * 24 * time.Hour, 4 << 30},
	"threat":  {30 * 24 * time.Hour, 1 << 30},
	"alert":   {90 * 24 * time.Hour, 512 << 20},
	"system":  {14 * 24 * time.Hour, 512 << 20},
	"audit":   {365 * 24 * time.Hour, 1 << 30},
	// What the network devices did: links, VLANs, MAC moves, PoE,
	// firmware, configuration (network devices ADR N5).
	"netdev":   {90 * 24 * time.Hour, 256 << 20},
	"identity": {90 * 24 * time.Hour, 128 << 20},
}

// Logs is the node's log store, or nil.
func (e *Engine) Logs() *logstore.Store { return e.logs }

func (e *Engine) openLogs() {
	if e.cfg.StorageDir == "" {
		return
	}
	s, err := logstore.Open(filepath.Join(e.cfg.StorageDir, "logs"), logstore.Options{})
	if err != nil {
		log.Printf("logs: %v (the Logs viewer shows the live view only)", err)
		return
	}
	e.logs = s
}

// startLogs feeds the store from the bus and the model's history, and
// prunes it every hour.
func (e *Engine) startLogs(ctx context.Context) {
	if e.logs == nil {
		return
	}
	sub := e.bus.SubscribeKinds(events.KindFirewallLog, events.KindAnomaly)
	var changes <-chan confstore.Event
	cancel := func() {}
	if e.conf.store != nil {
		changes, cancel = e.conf.store.Subscribe(64)
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer sub.Close()
		defer cancel()
		prune := time.NewTicker(time.Hour)
		defer prune.Stop()
		e.pruneLogs()
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-sub.C():
				switch p := ev.Payload.(type) {
				case events.FirewallLogPayload:
					e.logs.Add(logstore.Record{Time: ev.Time, Category: "traffic", Source: "nflog", Action: p.Action, Src: p.Src, Dst: p.Dst,
						SPort: int(p.SrcPort), DPort: int(p.DstPort), Proto: p.Proto, RuleID: p.RuleID, Rule: p.Rule,
						InIface: p.InIface, OutIface: p.OutIface, Extra: map[string]any{"chain": p.Chain, "length": p.Length}})
				case events.AnomalyPayload:
					e.logs.Add(logstore.Record{Time: ev.Time, Category: "alert", Source: ev.Source, Severity: p.Severity, Message: p.Message})
				}
			case ch, ok := <-changes:
				if !ok {
					changes = nil
					continue
				}
				if ch.Resync {
					continue
				}
				for _, c := range ch.Changes {
					e.logs.Add(logstore.Record{Time: time.Now(), Category: "audit", Source: "config", Action: string(c.Type),
						Message: fmt.Sprintf("%s %s %s (record %d)", c.Type, c.Kind, c.Name, ch.Index), Extra: map[string]any{"kind": c.Kind, "id": c.ID, "actor": ch.Actor}})
				}
			case <-prune.C:
				e.pruneLogs()
			}
		}
	}()
}

func (e *Engine) pruneLogs() {
	now := time.Now()
	for c, r := range logRetention {
		if n, err := e.logs.Prune(c, r.age, r.bytes, now); err != nil {
			log.Printf("logs: pruning %s: %v", c, err)
		} else if n > 0 {
			log.Printf("logs: %d old day files of %s removed", n, c)
		}
	}
}

// logAudit writes an audit row to the store as well.
func (e *Engine) logAudit(actor, op, args, result string) {
	if e.logs == nil {
		return
	}
	act := "ok"
	if result != "ok" {
		act = "failed"
	}
	e.logs.Add(logstore.Record{Time: time.Now(), Category: "audit", Source: "engine", Action: act,
		Message: strings.TrimSpace(op + " " + args), Extra: map[string]any{"actor": actor, "result": result}})
}

// LogWriter is an io.Writer for the program's log package: each line is
// a system record (the line also goes where it went before).
func (e *Engine) LogWriter() *lineWriter { return &lineWriter{e: e} }

type lineWriter struct {
	e   *Engine
	mu  sync.Mutex
	buf []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimSpace(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
		if line == "" || w.e.logs == nil {
			continue
		}
		// "2026/11/23 07:22:02 default data: …": the package's own time
		// goes; the record has its own.
		if len(line) > 20 && line[4] == '/' && line[10] == ' ' {
			line = line[20:]
		}
		source, msg, ok := strings.Cut(line, ": ")
		if !ok || strings.ContainsAny(source, " /") || len(source) > 32 {
			source, msg = "testudo", line
		}
		w.e.logs.Add(logstore.Record{Time: time.Now(), Category: "system", Source: source, Message: msg})
	}
	return len(p), nil
}

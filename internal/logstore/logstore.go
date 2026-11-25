// Package logstore keeps the node's log records (ADR 0011): one SQLite
// file per category and day under its directory, so retention is a file
// delete, each index stays small and log writes stay away from the main
// database. Records are written by one goroutine per category in batches;
// writing never blocks the caller (a full queue drops its oldest record
// and counts it). Queries take the console table's terms (internal/query)
// and read the day files newest first; free text goes through FTS5.
package logstore

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"

	"github.com/noahzmr/testudo/internal/query"
)

// Categories a record belongs to; each has its own files.
var Categories = []string{"traffic", "threat", "alert", "system", "audit", "netdev", "identity", "nac"}

// Record is one log line.
type Record struct {
	ID       string         `json:"id,omitempty"` // day, time and row: the cursor
	Time     time.Time      `json:"time"`
	Category string         `json:"category"`
	Source   string         `json:"source,omitempty"` // nflog, suricata, engine, …
	Severity string         `json:"severity,omitempty"`
	Action   string         `json:"action,omitempty"` // accept, drop, reject, alert
	Src      string         `json:"src,omitempty"`
	Dst      string         `json:"dst,omitempty"`
	SPort    int            `json:"sport,omitempty"`
	DPort    int            `json:"dport,omitempty"`
	Proto    string         `json:"proto,omitempty"`
	RuleID   string         `json:"rule_id,omitempty"`
	Rule     string         `json:"rule,omitempty"`
	InIface  string         `json:"in_iface,omitempty"`
	OutIface string         `json:"out_iface,omitempty"`
	Message  string         `json:"message,omitempty"`
	Extra    map[string]any `json:"extra,omitempty"`
}

const schema = `
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
CREATE TABLE IF NOT EXISTS r (
  ts INTEGER NOT NULL, source TEXT, sev TEXT, action TEXT,
  src TEXT, dst TEXT, srck TEXT, dstk TEXT, sport INTEGER, dport INTEGER, proto TEXT,
  rule_id TEXT, rule TEXT, iin TEXT, iout TEXT, msg TEXT, extra TEXT);
CREATE INDEX IF NOT EXISTS r_ts ON r(ts);
CREATE INDEX IF NOT EXISTS r_action ON r(action, ts);
CREATE INDEX IF NOT EXISTS r_srck ON r(srck);
CREATE INDEX IF NOT EXISTS r_dstk ON r(dstk);
CREATE INDEX IF NOT EXISTS r_dport ON r(dport);
CREATE INDEX IF NOT EXISTS r_rule ON r(rule_id);
CREATE VIRTUAL TABLE IF NOT EXISTS f USING fts5(text, content='', contentless_delete=1);
`

// Options size the store.
type Options struct {
	// Queue is how many records may wait per category; Batch and Every
	// say how many go in one transaction, and how long one may wait.
	Queue int
	Batch int
	Every time.Duration
}

// Store is the node's log store.
type Store struct {
	dir  string
	opts Options
	cats map[string]*category
	wg   sync.WaitGroup
	stop context.CancelFunc
}

type category struct {
	name    string
	dir     string
	in      chan Record
	dropped atomic.Uint64
	written atomic.Uint64

	mu   sync.Mutex
	days map[string]*sql.DB
}

// Open opens (or makes) the store under dir and starts its writers.
func Open(dir string, o Options) (*Store, error) {
	if o.Queue <= 0 {
		o.Queue = 65536
	}
	if o.Batch <= 0 {
		o.Batch = 500
	}
	if o.Every <= 0 {
		o.Every = 250 * time.Millisecond
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Store{dir: dir, opts: o, cats: map[string]*category{}, stop: cancel}
	for _, c := range Categories {
		d := filepath.Join(dir, c)
		if err := os.MkdirAll(d, 0o700); err != nil {
			cancel()
			return nil, err
		}
		cat := &category{name: c, dir: d, in: make(chan Record, o.Queue), days: map[string]*sql.DB{}}
		s.cats[c] = cat
		s.wg.Add(1)
		go s.writer(ctx, cat)
	}
	return s, nil
}

// Close writes what waits and closes the files.
func (s *Store) Close() error {
	s.stop()
	s.wg.Wait()
	for _, c := range s.cats {
		c.mu.Lock()
		for _, db := range c.days {
			db.Close()
		}
		c.days = map[string]*sql.DB{}
		c.mu.Unlock()
	}
	return nil
}

// Add queues a record; it never blocks. A full queue drops its oldest.
func (s *Store) Add(r Record) {
	c := s.cats[r.Category]
	if c == nil {
		return
	}
	if r.Time.IsZero() {
		r.Time = time.Now()
	}
	for {
		select {
		case c.in <- r:
			return
		default:
			select {
			case <-c.in:
				c.dropped.Add(1)
			default:
			}
		}
	}
}

func dayOf(t time.Time) string { return t.UTC().Format("2006-01-02") }

func (c *category) db(day string) (*sql.DB, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if db := c.days[day]; db != nil {
		return db, nil
	}
	path := filepath.Join(c.dir, day+".db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("logstore: %s: %w", path, err)
	}
	_ = os.Chmod(path, 0o600)
	c.days[day] = db
	// Keep the newest few days open; the others close until asked.
	if len(c.days) > 3 {
		var ks []string
		for k := range c.days {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks[:len(ks)-3] {
			if k != day {
				c.days[k].Close()
				delete(c.days, k)
			}
		}
	}
	return db, nil
}

func (s *Store) writer(ctx context.Context, c *category) {
	defer s.wg.Done()
	tick := time.NewTicker(s.opts.Every)
	defer tick.Stop()
	batch := make([]Record, 0, s.opts.Batch)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := c.write(batch); err == nil {
			c.written.Add(uint64(len(batch)))
		} else {
			c.dropped.Add(uint64(len(batch)))
		}
		batch = batch[:0]
	}
	for {
		select {
		case <-ctx.Done():
			for {
				select {
				case r := <-c.in:
					batch = append(batch, r)
					if len(batch) >= s.opts.Batch {
						flush()
					}
				default:
					flush()
					return
				}
			}
		case r := <-c.in:
			batch = append(batch, r)
			if len(batch) >= s.opts.Batch {
				flush()
			}
		case <-tick.C:
			flush()
		}
	}
}

// key makes an address sortable: 32 hex digits of its 16-byte form, so a
// network is a range of keys.
func key(a string) string {
	ip, err := netip.ParseAddr(a)
	if err != nil {
		return ""
	}
	b := ip.As16()
	return hex.EncodeToString(b[:])
}

func (c *category) write(rs []Record) error {
	byDay := map[string][]Record{}
	for _, r := range rs {
		d := dayOf(r.Time)
		byDay[d] = append(byDay[d], r)
	}
	for day, list := range byDay {
		db, err := c.db(day)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		ins, err := tx.Prepare(`INSERT INTO r (ts, source, sev, action, src, dst, srck, dstk, sport, dport, proto, rule_id, rule, iin, iout, msg, extra)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			return err
		}
		fts, err := tx.Prepare(`INSERT INTO f (rowid, text) VALUES (?, ?)`)
		if err != nil {
			tx.Rollback()
			return err
		}
		for _, r := range list {
			var extra []byte
			if len(r.Extra) > 0 {
				extra, _ = json.Marshal(r.Extra)
			}
			res, err := ins.Exec(r.Time.UnixMilli(), r.Source, r.Severity, strings.ToLower(r.Action), r.Src, r.Dst, key(r.Src), key(r.Dst),
				r.SPort, r.DPort, strings.ToLower(r.Proto), r.RuleID, r.Rule, r.InIface, r.OutIface, r.Message, string(extra))
			if err != nil {
				tx.Rollback()
				return err
			}
			if text := strings.TrimSpace(r.Message + " " + r.Rule + " " + r.Source); text != "" {
				id, _ := res.LastInsertId()
				if _, err := fts.Exec(id, text); err != nil {
					tx.Rollback()
					return err
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// Query asks one category.
type Query struct {
	Category string
	Q        string // the table's terms
	From, To time.Time
	Limit    int
	// Before is a cursor (a record's ID): only older records.
	Before string
}

// ErrCategory is an unknown category.
var ErrCategory = errors.New("logstore: no such category")

// where turns the terms into SQL over r.
func where(terms []query.Term) (string, []any, error) {
	var parts []string
	var args []any
	for _, t := range terms {
		var ors []string
		for _, v := range t.Values {
			c, a, err := cond(t.Field, v)
			if err != nil {
				return "", nil, err
			}
			ors = append(ors, c)
			args = append(args, a...)
		}
		p := "(" + strings.Join(ors, " OR ") + ")"
		if t.Neg {
			p = "NOT " + p
		}
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		return "1", nil, nil
	}
	return strings.Join(parts, " AND "), args, nil
}

// addr is a condition on an address column's key: one address, or a
// network as a range of keys.
func addr(col, v string) (string, []any, error) {
	if p, err := netip.ParsePrefix(v); err == nil {
		p = p.Masked()
		lo := p.Addr()
		hi := lo.As16()
		bits := p.Bits()
		if lo.Is4() {
			bits += 96
		}
		for i := bits; i < 128; i++ {
			hi[i/8] |= 1 << (7 - i%8)
		}
		l := lo.As16()
		return col + " BETWEEN ? AND ?", []any{hex.EncodeToString(l[:]), hex.EncodeToString(hi[:])}, nil
	}
	if k := key(v); k != "" {
		return col + " = ?", []any{k}, nil
	}
	return "", nil, fmt.Errorf("%q is not an address or a network", v)
}

// port is a condition on a port column: a port, a range or a comparison.
func port(col, v string) (string, []any, error) {
	if a, b, ok := strings.Cut(v, "-"); ok && a != "" {
		x, err1 := strconv.Atoi(a)
		y, err2 := strconv.Atoi(b)
		if err1 != nil || err2 != nil {
			return "", nil, fmt.Errorf("%q is not a port range", v)
		}
		return col + " BETWEEN ? AND ?", []any{x, y}, nil
	}
	for _, op := range []string{">=", "<=", ">", "<"} {
		if strings.HasPrefix(v, op) {
			n, err := strconv.Atoi(v[len(op):])
			if err != nil {
				return "", nil, fmt.Errorf("%q is not a port", v)
			}
			return col + " " + op + " ?", []any{n}, nil
		}
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return "", nil, fmt.Errorf("%q is not a port", v)
	}
	return col + " = ?", []any{n}, nil
}

var textCols = map[string]string{"action": "action", "proto": "proto", "rule": "rule", "rule_id": "rule_id", "source": "source",
	"severity": "sev", "sev": "sev"}

func cond(field, v string) (string, []any, error) {
	switch field {
	case "":
		// Free text: every word, as a phrase, through FTS5.
		q := `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
		return "rowid IN (SELECT rowid FROM f WHERE f MATCH ?)", []any{q}, nil
	case "src":
		return addr("srck", v)
	case "dst":
		return addr("dstk", v)
	case "addr", "ip":
		a, x, err := addr("srck", v)
		if err != nil {
			return "", nil, err
		}
		b, y, _ := addr("dstk", v)
		return "(" + a + " OR " + b + ")", append(x, y...), nil
	case "sport":
		return port("sport", v)
	case "dport":
		return port("dport", v)
	case "port":
		a, x, err := port("sport", v)
		if err != nil {
			return "", nil, err
		}
		b, y, _ := port("dport", v)
		return "(" + a + " OR " + b + ")", append(x, y...), nil
	case "iface", "in", "out":
		switch field {
		case "in":
			return "iin = ?", []any{v}, nil
		case "out":
			return "iout = ?", []any{v}, nil
		}
		return "(iin = ? OR iout = ?)", []any{v, v}, nil
	}
	if col, ok := textCols[field]; ok {
		if field == "action" || field == "proto" {
			v = strings.ToLower(v)
		}
		return col + " = ?", []any{v}, nil
	}
	return "", nil, fmt.Errorf("logs have no field %q", field)
}

// days lists the category's day files between from and to, newest first.
func (c *category) daysBetween(from, to time.Time) []string {
	ents, _ := os.ReadDir(c.dir)
	var out []string
	lo, hi := dayOf(from), dayOf(to)
	for _, e := range ents {
		d, ok := strings.CutSuffix(e.Name(), ".db")
		if !ok || d < lo || d > hi {
			continue
		}
		out = append(out, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out
}

// Find answers q: records newest first, at most Limit (default 200), and
// the cursor of the next page when there is more.
func (s *Store) Find(ctx context.Context, q Query) ([]Record, string, error) {
	c := s.cats[q.Category]
	if c == nil {
		return nil, "", ErrCategory
	}
	if q.Limit <= 0 || q.Limit > 5000 {
		q.Limit = 200
	}
	if q.To.IsZero() {
		q.To = time.Now()
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-24 * time.Hour)
	}
	w, args, err := where(query.Parse(q.Q))
	if err != nil {
		return nil, "", err
	}
	beforeDay, beforeTS, beforeRow := "", int64(0), int64(0)
	if q.Before != "" {
		parts := strings.Split(q.Before, ":")
		if len(parts) != 3 {
			return nil, "", errors.New("logstore: a bad cursor")
		}
		ts, err1 := strconv.ParseInt(parts[1], 10, 64)
		row, err2 := strconv.ParseInt(parts[2], 10, 64)
		if err1 != nil || err2 != nil {
			return nil, "", errors.New("logstore: a bad cursor")
		}
		beforeDay, beforeTS, beforeRow = parts[0], ts, row
	}
	var out []Record
	for _, day := range c.daysBetween(q.From, q.To) {
		if beforeDay != "" && day > beforeDay {
			continue
		}
		db, err := c.db(day)
		if err != nil {
			return nil, "", err
		}
		sqlq := `SELECT rowid, ts, source, sev, action, src, dst, sport, dport, proto, rule_id, rule, iin, iout, msg, extra FROM r
			WHERE ts BETWEEN ? AND ? AND ` + w
		a := append([]any{q.From.UnixMilli(), q.To.UnixMilli()}, args...)
		if day == beforeDay {
			sqlq += " AND (ts < ? OR (ts = ? AND rowid < ?))"
			a = append(a, beforeTS, beforeTS, beforeRow)
		}
		sqlq += " ORDER BY ts DESC, rowid DESC LIMIT ?"
		a = append(a, q.Limit+1-len(out))
		rows, err := db.QueryContext(ctx, sqlq, a...)
		if err != nil {
			return nil, "", err
		}
		for rows.Next() {
			var r Record
			var row, ts int64
			var src, dst, sev, action, source, proto, ruleID, rule, iin, iout, msg, extra sql.NullString
			var sport, dport sql.NullInt64
			if err := rows.Scan(&row, &ts, &source, &sev, &action, &src, &dst, &sport, &dport, &proto, &ruleID, &rule, &iin, &iout, &msg, &extra); err != nil {
				rows.Close()
				return nil, "", err
			}
			r.ID = day + ":" + strconv.FormatInt(ts, 10) + ":" + strconv.FormatInt(row, 10)
			r.Time, r.Category = time.UnixMilli(ts), q.Category
			r.Source, r.Severity, r.Action, r.Src, r.Dst = source.String, sev.String, action.String, src.String, dst.String
			r.SPort, r.DPort, r.Proto, r.RuleID, r.Rule = int(sport.Int64), int(dport.Int64), proto.String, ruleID.String, rule.String
			r.InIface, r.OutIface, r.Message = iin.String, iout.String, msg.String
			if extra.String != "" {
				_ = json.Unmarshal([]byte(extra.String), &r.Extra)
			}
			out = append(out, r)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, "", err
		}
		if len(out) > q.Limit {
			break
		}
	}
	next := ""
	if len(out) > q.Limit {
		out = out[:q.Limit]
		next = out[len(out)-1].ID
	}
	return out, next, nil
}

// Bucket is one step of a histogram: its start and the counts by the
// grouping field's value.
type Bucket struct {
	Start  time.Time      `json:"start"`
	Counts map[string]int `json:"counts"`
}

// Histogram counts q's records per step, grouped by a field (action,
// proto, severity, source or none).
func (s *Store) Histogram(ctx context.Context, q Query, step time.Duration, by string) ([]Bucket, error) {
	c := s.cats[q.Category]
	if c == nil {
		return nil, ErrCategory
	}
	if q.To.IsZero() {
		q.To = time.Now()
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-24 * time.Hour)
	}
	if step <= 0 {
		step = q.To.Sub(q.From) / 60
	}
	group := map[string]string{"action": "action", "proto": "proto", "severity": "sev", "source": "source", "": "''"}[by]
	if group == "" {
		return nil, fmt.Errorf("logstore: cannot group by %q", by)
	}
	w, args, err := where(query.Parse(q.Q))
	if err != nil {
		return nil, err
	}
	ms := step.Milliseconds()
	buckets := map[int64]map[string]int{}
	for _, day := range c.daysBetween(q.From, q.To) {
		db, err := c.db(day)
		if err != nil {
			return nil, err
		}
		rows, err := db.QueryContext(ctx, `SELECT (ts / ?) * ? AS b, COALESCE(`+group+`, ''), count(*) FROM r
			WHERE ts BETWEEN ? AND ? AND `+w+` GROUP BY 1, 2`, append([]any{ms, ms, q.From.UnixMilli(), q.To.UnixMilli()}, args...)...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var b int64
			var g string
			var n int
			if err := rows.Scan(&b, &g, &n); err != nil {
				rows.Close()
				return nil, err
			}
			if buckets[b] == nil {
				buckets[b] = map[string]int{}
			}
			buckets[b][g] += n
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	out := make([]Bucket, 0, len(buckets))
	for b, m := range buckets {
		out = append(out, Bucket{Start: time.UnixMilli(b), Counts: m})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}

// Stats is what a category holds and what it lost.
type Stats struct {
	Category string `json:"category"`
	Days     int    `json:"days"`
	Bytes    int64  `json:"bytes"`
	Written  uint64 `json:"written"`
	Dropped  uint64 `json:"dropped"`
	Queued   int    `json:"queued"`
}

// Stats reports each category.
func (s *Store) Stats() []Stats {
	var out []Stats
	for _, name := range Categories {
		c := s.cats[name]
		st := Stats{Category: name, Written: c.written.Load(), Dropped: c.dropped.Load(), Queued: len(c.in)}
		ents, _ := os.ReadDir(c.dir)
		for _, e := range ents {
			if info, err := e.Info(); err == nil {
				st.Bytes += info.Size()
				if strings.HasSuffix(e.Name(), ".db") {
					st.Days++
				}
			}
		}
		out = append(out, st)
	}
	return out
}

// Prune deletes a category's oldest day files while they are older than
// maxAge or the category is larger than maxBytes (zero: no bound). The
// day being written is never deleted.
func (s *Store) Prune(category string, maxAge time.Duration, maxBytes int64, now time.Time) (int, error) {
	c := s.cats[category]
	if c == nil {
		return 0, ErrCategory
	}
	days := c.daysBetween(time.Time{}, now.Add(24*time.Hour))
	sort.Strings(days) // oldest first
	size := func(d string) int64 {
		var n int64
		for _, suf := range []string{".db", ".db-wal", ".db-shm"} {
			if info, err := os.Stat(filepath.Join(c.dir, d+suf)); err == nil {
				n += info.Size()
			}
		}
		return n
	}
	var total int64
	for _, d := range days {
		total += size(d)
	}
	today, removed := dayOf(now), 0
	for _, d := range days {
		old := maxAge > 0 && d < dayOf(now.Add(-maxAge))
		big := maxBytes > 0 && total > maxBytes
		if d == today || (!old && !big) {
			continue
		}
		c.mu.Lock()
		if db := c.days[d]; db != nil {
			db.Close()
			delete(c.days, d)
		}
		c.mu.Unlock()
		n := size(d)
		for _, suf := range []string{".db", ".db-wal", ".db-shm"} {
			_ = os.Remove(filepath.Join(c.dir, d+suf))
		}
		total -= n
		removed++
	}
	return removed, nil
}

// Count is how often a value occurs.
type Count struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// topCols are the fields Top counts by.
var topCols = map[string]string{"src": "src", "dst": "dst", "dport": "dport", "sport": "sport", "rule": "rule", "action": "action",
	"proto": "proto", "source": "source", "severity": "sev", "in": "iin", "out": "iout"}

// Top counts q's records by a field and answers the n most frequent
// values.
func (s *Store) Top(ctx context.Context, q Query, field string, n int) ([]Count, error) {
	c := s.cats[q.Category]
	if c == nil {
		return nil, ErrCategory
	}
	col, ok := topCols[field]
	if !ok {
		return nil, fmt.Errorf("logstore: cannot count by %q", field)
	}
	if n <= 0 || n > 100 {
		n = 10
	}
	if q.To.IsZero() {
		q.To = time.Now()
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-24 * time.Hour)
	}
	w, args, err := where(query.Parse(q.Q))
	if err != nil {
		return nil, err
	}
	sum := map[string]int{}
	for _, day := range c.daysBetween(q.From, q.To) {
		db, err := c.db(day)
		if err != nil {
			return nil, err
		}
		// Per day more than n, so the merge across days is right for the
		// values that matter.
		rows, err := db.QueryContext(ctx, `SELECT CAST(`+col+` AS TEXT), count(*) FROM r WHERE ts BETWEEN ? AND ? AND `+w+
			` AND `+col+` IS NOT NULL AND `+col+` != '' AND `+col+` != 0 GROUP BY 1 ORDER BY 2 DESC LIMIT ?`,
			append(append([]any{q.From.UnixMilli(), q.To.UnixMilli()}, args...), n*5)...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var v string
			var k int
			if err := rows.Scan(&v, &k); err != nil {
				rows.Close()
				return nil, err
			}
			sum[v] += k
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	out := make([]Count, 0, len(sum))
	for v, k := range sum {
		out = append(out, Count{Value: v, Count: k})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Value < out[j].Value
	})
	if len(out) > n {
		out = out[:n]
	}
	return out, nil
}

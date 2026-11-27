// Package tsdb keeps the series the overview dashboards draw (ADR O1,
// docs/decisions/0021-overview-dashboards.md). Each series is one file of
// fixed size holding three rings: one point a minute for 48 hours, one
// every five minutes for 30 days and one an hour for 13 months. A point
// is the bucket's number, its average, its maximum and how many values
// made it; a slot whose bucket number is not the one asked for is empty,
// so a ring needs no head pointer and nothing ever has to be pruned. The
// size is bounded from the first day: the files are as big on day one as
// after a year, and a store refuses new series beyond its cap instead of
// growing.
//
// Every record writes its buckets through to the file, so a restart loses
// nothing: the first record after it continues the bucket it finds.
package tsdb

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Tier is one ring: its step and how many slots it holds.
type Tier struct {
	Name  string
	Step  time.Duration
	Slots int
}

// Tiers are the three resolutions, finest first.
var Tiers = []Tier{
	{Name: "1m", Step: time.Minute, Slots: 48 * 60},
	{Name: "5m", Step: 5 * time.Minute, Slots: 30 * 24 * 12},
	{Name: "1h", Step: time.Hour, Slots: 396 * 24},
}

// slotSize: bucket (uint32), average (float32), maximum (float32), count
// (uint32).
const slotSize = 16

// MaxPoints is the most points a line carries to a caller; a longer range
// gets a coarser step.
const MaxPoints = 1000

// DefaultMaxSeries is the cap of series per store (ADR O1).
const DefaultMaxSeries = 2000

// ErrFull says the store holds as many series as it may.
var ErrFull = errors.New("tsdb: series cap reached")

// Labels name one series of a metric: site, node, zone, iface, gateway,
// tunnel, rule, service.
type Labels map[string]string

// Key is the series' identity: the metric name and its labels, sorted.
func (l Labels) Key(name string) string {
	ks := make([]string, 0, len(l))
	for k := range l {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var b strings.Builder
	b.WriteString(name)
	b.WriteByte('{')
	for i, k := range ks {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(l[k])
	}
	b.WriteByte('}')
	return b.String()
}

// matches says whether every label of m has the same value in l.
func (l Labels) matches(m Labels) bool {
	for k, v := range m {
		if l[k] != v {
			return false
		}
	}
	return true
}

// Point is one bucket of a line.
type Point struct {
	T   time.Time
	Avg float64
	Max float64
}

// Line is one series' points in time order; a bucket without data is
// absent, not zero.
type Line struct {
	Labels Labels
	Points []Point
}

type series struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Labels Labels `json:"labels"`
	acc    []bucket
}

type bucket struct {
	n   uint32
	set bool
	sum float64
	max float64
	num uint32
}

// Options configure a store.
type Options struct {
	Dir       string
	MaxSeries int
	Now       func() time.Time
	// Tiers are the store's resolutions, finest first (Tiers when nil).
	// A store keeps the tiers it was made with.
	Tiers []Tier
}

// DB is one node's store.
type DB struct {
	tiers   []Tier
	dir     string
	max     int
	now     func() time.Time
	mu      sync.Mutex
	byKey   map[string]*series
	refused uint64
}

// Open opens (and creates) the store in dir.
func Open(o Options) (*DB, error) {
	if o.Dir == "" {
		return nil, errors.New("tsdb: no directory")
	}
	if err := os.MkdirAll(o.Dir, 0o750); err != nil {
		return nil, err
	}
	db := &DB{tiers: o.Tiers, dir: o.Dir, max: o.MaxSeries, now: o.Now, byKey: map[string]*series{}}
	if db.tiers == nil {
		db.tiers = Tiers
	}
	if db.max <= 0 {
		db.max = DefaultMaxSeries
	}
	if db.now == nil {
		db.now = time.Now
	}
	b, err := os.ReadFile(filepath.Join(o.Dir, "index.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(b) > 0 {
		var list []*series
		if err := json.Unmarshal(b, &list); err != nil {
			return nil, fmt.Errorf("tsdb: index: %w", err)
		}
		for _, s := range list {
			s.acc = make([]bucket, len(db.tiers))
			db.byKey[s.Labels.Key(s.Name)] = s
		}
	}
	return db, nil
}

func (db *DB) path(s *series) string { return filepath.Join(db.dir, s.ID+".ts") }

// fileSize is one series file: the rings back to back.
func (db *DB) fileSize() int64 {
	var n int64
	for _, t := range db.tiers {
		n += int64(t.Slots) * slotSize
	}
	return n
}

func (db *DB) offset(tier int) int64 {
	var n int64
	for i := range tier {
		n += int64(db.tiers[i].Slots) * slotSize
	}
	return n
}

// get finds or makes the series; the caller holds the lock.
func (db *DB) get(name string, labels Labels, create bool) (*series, error) {
	k := labels.Key(name)
	if s := db.byKey[k]; s != nil {
		return s, nil
	}
	if !create {
		return nil, nil
	}
	if len(db.byKey) >= db.max {
		db.refused++
		return nil, ErrFull
	}
	h := fnv.New64a()
	h.Write([]byte(k))
	id := fmt.Sprintf("%016x", h.Sum64())
	for n := 1; db.idTaken(id); n++ {
		id = fmt.Sprintf("%016x-%d", h.Sum64(), n)
	}
	cp := Labels{}
	maps.Copy(cp, labels)
	s := &series{ID: id, Name: name, Labels: cp, acc: make([]bucket, len(db.tiers))}
	f, err := os.OpenFile(db.path(s), os.O_CREATE|os.O_RDWR, 0o640)
	if err != nil {
		return nil, err
	}
	err = f.Truncate(db.fileSize())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	db.byKey[k] = s
	return s, db.writeIndex()
}

func (db *DB) idTaken(id string) bool {
	for _, s := range db.byKey {
		if s.ID == id {
			return true
		}
	}
	return false
}

func (db *DB) writeIndex() error {
	list := make([]*series, 0, len(db.byKey))
	for _, s := range db.byKey {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	tmp := filepath.Join(db.dir, "index.json.tmp")
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(db.dir, "index.json"))
}

// Sample is one value of one series.
type Sample struct {
	Name   string
	Labels Labels
	Value  float64
}

// Record stores samples taken at t. A sample of a new series beyond the
// cap is counted and dropped; the others are stored.
func (db *DB) Record(t time.Time, samples ...Sample) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	var firstErr error
	for _, sm := range samples {
		if math.IsNaN(sm.Value) || math.IsInf(sm.Value, 0) {
			continue
		}
		s, err := db.get(sm.Name, sm.Labels, true)
		if err != nil {
			if firstErr == nil && !errors.Is(err, ErrFull) {
				firstErr = err
			}
			continue
		}
		if err := db.write(s, t, sm.Value); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// write adds v to the bucket of every tier and writes the buckets through.
func (db *DB) write(s *series, t time.Time, v float64) error {
	f, err := os.OpenFile(db.path(s), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return db.writeTo(f, s, t, v)
}

// Value is one value at one moment, for Import.
type Value struct {
	T time.Time
	V float64
}

// Import stores many values of one series in time order with one open of
// its file: the one-time move of older history into the store.
func (db *DB) Import(name string, labels Labels, vals []Value) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	s, err := db.get(name, labels, true)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(db.path(s), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, v := range vals {
		if math.IsNaN(v.V) || math.IsInf(v.V, 0) {
			continue
		}
		if err := db.writeTo(f, s, v.T, v.V); err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) writeTo(f *os.File, s *series, t time.Time, v float64) error {
	var slot [slotSize]byte
	for i, tier := range db.tiers {
		n := uint32(t.Unix() / int64(tier.Step/time.Second))
		pos := db.offset(i) + int64(n%uint32(tier.Slots))*slotSize
		a := &s.acc[i]
		if !a.set || a.n != n {
			// A new bucket, or the first record since a restart: go on
			// with what the file holds for this bucket.
			*a = bucket{n: n, set: true}
			if _, err := f.ReadAt(slot[:], pos); err == nil && binary.LittleEndian.Uint32(slot[0:4]) == n && n != 0 {
				a.num = binary.LittleEndian.Uint32(slot[12:16])
				a.sum = float64(math.Float32frombits(binary.LittleEndian.Uint32(slot[4:8]))) * float64(a.num)
				a.max = float64(math.Float32frombits(binary.LittleEndian.Uint32(slot[8:12])))
			}
		}
		if a.num == 0 || v > a.max {
			a.max = v
		}
		a.sum += v
		a.num++
		binary.LittleEndian.PutUint32(slot[0:4], n)
		binary.LittleEndian.PutUint32(slot[4:8], math.Float32bits(float32(a.sum/float64(a.num))))
		binary.LittleEndian.PutUint32(slot[8:12], math.Float32bits(float32(a.max)))
		binary.LittleEndian.PutUint32(slot[12:16], a.num)
		if _, err := f.WriteAt(slot[:], pos); err != nil {
			return err
		}
	}
	return nil
}

// TierFor is the finest tier that still holds from, and the step a range
// from..to is drawn in: at least step, a multiple of the tier's step, and
// coarse enough for MaxPoints.
func (db *DB) TierFor(from, to time.Time, step time.Duration) (int, time.Duration) {
	now := db.now()
	tier := len(db.tiers) - 1
	for i, t := range db.tiers {
		if now.Sub(from) <= t.Step*time.Duration(t.Slots) {
			tier = i
			break
		}
	}
	ts := db.tiers[tier].Step
	if step < ts {
		step = ts
	}
	if span := to.Sub(from); span > 0 {
		if min := span / MaxPoints; step < min {
			step = min
		}
	}
	step = (step + ts - 1) / ts * ts
	return tier, step
}

// Query answers the lines of metric name whose labels match: one point
// per step from..to (average of averages weighted by count, maximum of
// maxima), buckets without data left out.
func (db *DB) Query(name string, match Labels, from, to time.Time, step time.Duration) ([]Line, time.Duration, error) {
	if !to.After(from) {
		return nil, 0, errors.New("tsdb: empty range")
	}
	tier, step := db.TierFor(from, to, step)
	db.mu.Lock()
	var list []*series
	for _, s := range db.byKey {
		if s.Name == name && s.Labels.matches(match) {
			list = append(list, s)
		}
	}
	db.mu.Unlock()
	sort.Slice(list, func(i, j int) bool { return list[i].Labels.Key("") < list[j].Labels.Key("") })
	var out []Line
	for _, s := range list {
		pts, err := db.read(s, tier, from, to, step)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, Line{Labels: s.Labels, Points: pts})
	}
	return out, step, nil
}

func (db *DB) read(s *series, tier int, from, to time.Time, step time.Duration) ([]Point, error) {
	t := db.tiers[tier]
	sec := int64(t.Step / time.Second)
	b0, b1 := uint32(from.Unix()/sec), uint32(to.Unix()/sec)
	if int(b1-b0)+1 > t.Slots {
		b0 = b1 - uint32(t.Slots) + 1
	}
	db.mu.Lock()
	f, err := os.Open(db.path(s))
	db.mu.Unlock()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	n := int(b1-b0) + 1
	buf := make([]byte, n*slotSize)
	// The range is contiguous in the ring or wraps once.
	start := int(b0 % uint32(t.Slots))
	first := n
	if start+n > t.Slots {
		first = t.Slots - start
	}
	if _, err := f.ReadAt(buf[:first*slotSize], db.offset(tier)+int64(start)*slotSize); err != nil {
		return nil, err
	}
	if first < n {
		if _, err := f.ReadAt(buf[first*slotSize:], db.offset(tier)); err != nil {
			return nil, err
		}
	}
	perStep := int64(step / t.Step)
	type agg struct {
		sum, max float64
		num      uint32
	}
	var pts []Point
	var cur agg
	curStep := int64(-1)
	flush := func() {
		if cur.num > 0 {
			pts = append(pts, Point{T: time.Unix(curStep*perStep*sec, 0), Avg: cur.sum / float64(cur.num), Max: cur.max})
		}
	}
	for i := range n {
		want := b0 + uint32(i)
		sl := buf[i*slotSize : (i+1)*slotSize]
		if binary.LittleEndian.Uint32(sl[0:4]) != want || want == 0 {
			continue
		}
		num := binary.LittleEndian.Uint32(sl[12:16])
		avg := float64(math.Float32frombits(binary.LittleEndian.Uint32(sl[4:8])))
		mx := float64(math.Float32frombits(binary.LittleEndian.Uint32(sl[8:12])))
		st := int64(want) / perStep
		if st != curStep {
			flush()
			cur, curStep = agg{max: mx}, st
		}
		cur.sum += avg * float64(num)
		cur.num += num
		if mx > cur.max {
			cur.max = mx
		}
	}
	flush()
	return pts, nil
}

// Stats says how many series the store holds and how many new ones it
// refused at the cap.
func (db *DB) Stats() (series int, refused uint64) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return len(db.byKey), db.refused
}

// Names lists the metric names held, each with its label sets.
func (db *DB) Names() map[string][]Labels {
	db.mu.Lock()
	defer db.mu.Unlock()
	out := map[string][]Labels{}
	for _, s := range db.byKey {
		out[s.Name] = append(out[s.Name], s.Labels)
	}
	return out
}

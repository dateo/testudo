package intel

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

// Export writes a source's records for other systems (ADR 0010): list
// (one value per line, for firewalls and DNS filters), csv, json or
// stix21 (a bundle of indicators).

// ExportFormats are the formats Export writes, and their media types.
var ExportFormats = map[string]string{
	"list":   "text/plain; charset=utf-8",
	"csv":    "text/csv; charset=utf-8",
	"json":   "application/json",
	"stix21": "application/stix+json;version=2.1",
}

// ErrNoRecords is a source that has no records here yet.
var ErrNoRecords = errors.New("intel: the source has no records on this node yet")

// Export writes the records of source id in format.
func (s *Store) Export(w io.Writer, id, name, format string) error {
	path, _, ok := s.RecordsFile(id)
	if !ok {
		return ErrNoRecords
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bufio.NewReader(zr))
	next := func() (Record, bool, error) {
		for {
			var r Record
			if err := dec.Decode(&r); errors.Is(err, io.EOF) {
				return r, false, nil
			} else if err != nil {
				return r, false, err
			}
			if r.Type != "" { // the file's header is no record
				return r, true, nil
			}
		}
	}
	return encode(w, name, format, next, time.Now().UTC())
}

func encode(w io.Writer, name, format string, next func() (Record, bool, error), now time.Time) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	each := func(fn func(Record) error) error {
		for {
			r, ok, err := next()
			if err != nil || !ok {
				return err
			}
			if err := fn(r); err != nil {
				return err
			}
		}
	}
	switch format {
	case "list":
		return each(func(r Record) error { _, err := fmt.Fprintln(bw, plain(r)); return err })
	case "csv":
		cw := csv.NewWriter(bw)
		_ = cw.Write([]string{"type", "value", "category", "confidence", "tags", "country", "asn", "service"})
		err := each(func(r Record) error {
			asn := ""
			if r.ASN != 0 {
				asn = strconv.FormatUint(uint64(r.ASN), 10)
			}
			conf := ""
			if r.Confidence != 0 {
				conf = strconv.Itoa(int(r.Confidence))
			}
			return cw.Write([]string{string(r.Type), plain(r), string(r.Category), conf, strings.Join(r.Tags, " "), r.Country, asn, r.Service})
		})
		cw.Flush()
		if err == nil {
			err = cw.Error()
		}
		return err
	case "json":
		bw.WriteString("[")
		first := true
		err := each(func(r Record) error {
			if !first {
				bw.WriteString(",")
			}
			first = false
			b, err := json.Marshal(map[string]any{"type": r.Type, "value": plain(r), "category": r.Category, "confidence": r.Confidence,
				"tags": r.Tags, "country": r.Country, "asn": r.ASN, "service": r.Service})
			if err != nil {
				return err
			}
			_, err = bw.Write(b)
			return err
		})
		bw.WriteString("]\n")
		return err
	case "stix21":
		ts := now.Format("2006-01-02T15:04:05.000Z")
		fmt.Fprintf(bw, `{"type":"bundle","id":"bundle--%s","objects":[`, stixID("bundle", name, ts))
		first := true
		err := each(func(r Record) error {
			pattern := stixPatternOf(r)
			if pattern == "" {
				return nil
			}
			if !first {
				bw.WriteString(",")
			}
			first = false
			ind := map[string]any{"type": "indicator", "spec_version": "2.1", "id": "indicator--" + stixID("indicator", name, string(r.Type)+r.Value),
				"created": ts, "modified": ts, "valid_from": ts, "pattern_type": "stix", "pattern": pattern, "name": name + ": " + plain(r)}
			if r.Category != "" {
				ind["labels"] = append([]string{string(r.Category)}, r.Tags...)
			} else if len(r.Tags) > 0 {
				ind["labels"] = r.Tags
			}
			if r.Confidence != 0 {
				ind["confidence"] = r.Confidence
			}
			b, err := json.Marshal(ind)
			if err != nil {
				return err
			}
			_, err = bw.Write(b)
			return err
		})
		bw.WriteString("]}\n")
		return err
	}
	return fmt.Errorf("intel: no export format %q (list, csv, json, stix21)", format)
}

// plain is a record's value as people write it: an address without /32.
func plain(r Record) string {
	if r.Type == Network {
		if p, err := netip.ParsePrefix(r.Value); err == nil && p.IsSingleIP() {
			return p.Addr().String()
		}
	}
	return r.Value
}

func stixPatternOf(r Record) string {
	q := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(plain(r))
	switch r.Type {
	case Network:
		if strings.Contains(r.Value, ":") {
			return "[ipv6-addr:value = '" + q + "']"
		}
		return "[ipv4-addr:value = '" + q + "']"
	case Domain:
		return "[domain-name:value = '" + q + "']"
	case URL:
		return "[url:value = '" + q + "']"
	}
	return ""
}

// stixID is a stable UUID (version 5 form) from its parts, so the same
// record exports under the same ID.
func stixID(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	b := h[:16]
	b[6] = b[6]&0x0f | 0x50
	b[8] = b[8]&0x3f | 0x80
	x := hex.EncodeToString(b)
	return x[:8] + "-" + x[8:12] + "-" + x[12:16] + "-" + x[16:20] + "-" + x[20:]
}

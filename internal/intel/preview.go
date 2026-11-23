package intel

import (
	"context"
	"io"
	"net/netip"
	"sort"
	"strings"
	"time"
)

// Preview is what a source would bring, read once and kept nowhere
// (POST /api/v1/intel/preview, ADR 0010).
type Preview struct {
	Records  int          `json:"records"`
	ByType   map[Type]int `json:"by_type"`
	Samples  []Record     `json:"samples"`
	Rejected int          `json:"rejected"`
	Rejects  []Reject     `json:"rejects,omitempty"`
	// Overlap is how many of its networks the sources here already name.
	Overlap []Overlap `json:"overlap,omitempty"`
	// Bytes is about what the records would take in memory.
	Bytes int64         `json:"bytes"`
	Took  time.Duration `json:"took_ns"`
	Error string        `json:"error,omitempty"`
}

// Reject is a value that is not a record, and why.
type Reject struct {
	Raw string `json:"raw"`
	Why string `json:"why"`
}

// Overlap is how many records another source shares.
type Overlap struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
}

const previewSamples = 20

// Preview reads src once: from content when given, else from where the
// source says (a download for https, the entries for local). Nothing is
// kept.
func (s *Store) Preview(ctx context.Context, src Source, content io.Reader) Preview {
	t0 := time.Now()
	out := Preview{ByType: map[Type]int{}}
	imp, ok := ImporterNamed(src.Importer)
	if !ok {
		out.Error = "unknown format " + src.Importer
		return out
	}
	opts := src.Options
	opts.Reject = func(raw, why string) {
		out.Rejected++
		if len(out.Rejects) < previewSamples {
			if len(raw) > 200 {
				raw = raw[:200] + "…"
			}
			out.Rejects = append(out.Rejects, Reject{Raw: raw, Why: why})
		}
	}
	body := content
	switch {
	case body != nil:
	case src.Transport == "local":
		body = strings.NewReader(strings.Join(src.Entries, "\n"))
	case src.Transport == "upload":
		out.Error = "an upload source is previewed with the file: paste or send it"
		return out
	default:
		d := Download{URL: src.URL, Token: src.Token, Auth: src.Auth, Dir: s.Dir, Client: s.Client, Now: s.now()}
		got, err := Fetch(ctx, d)
		if err != nil {
			out.Error = err.Error()
			return out
		}
		defer got.Close()
		b, err := got.Open(imp.Member)
		if err != nil {
			out.Error = err.Error()
			return out
		}
		body = b
	}
	idx := s.Index()
	overlap := map[string]int{}
	err := imp.Read(io.LimitReader(body, maxDownload), opts, func(r Record) error {
		if err := r.Normalize(); err != nil {
			return nil
		}
		out.Records++
		out.ByType[r.Type]++
		out.Bytes += int64(len(r.Value)) + 48
		if len(out.Samples) < previewSamples {
			out.Samples = append(out.Samples, r)
		}
		if r.Type == Network && idx != nil {
			if p, err := netip.ParsePrefix(r.Value); err == nil {
				for _, th := range idx.Lookup(p.Addr()).Threats {
					overlap[th.Source]++
				}
			}
		}
		return nil
	})
	if err != nil {
		out.Error = err.Error()
	}
	for name, n := range overlap {
		out.Overlap = append(out.Overlap, Overlap{Source: name, Count: n})
	}
	sort.Slice(out.Overlap, func(a, b int) bool { return out.Overlap[a].Count > out.Overlap[b].Count })
	out.Took = time.Since(t0)
	return out
}

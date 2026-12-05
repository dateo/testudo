package confapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/logstore"
)

// The log store (ADR 0011): records by the table's terms, newest first
// with a cursor; a histogram per step grouped by a field; what each
// category holds. Traffic and threat records are the firewall's to read,
// the rest the system's.

// logArea is the permission area that reads each category: the area of
// the objects the records are about. Every category of the store has one
// (TestLogAreas).
var logArea = map[string]string{"traffic": "firewall", "threat": "firewall", "alert": SystemArea, "system": SystemArea, "audit": SystemArea,
	"netdev": "discovery", "identity": SystemArea, "nac": "nac"}

// logQuery reads category, q, from and to (unix milliseconds), or range
// (a duration back from now).
func (s *Server) logQuery(w http.ResponseWriter, r *http.Request) (logstore.Query, bool) {
	v := r.URL.Query()
	q := logstore.Query{Category: v.Get("category"), Q: v.Get("q"), Before: v.Get("cursor")}
	if q.Category == "" {
		q.Category = "traffic"
	}
	area, ok := logArea[q.Category]
	if !ok {
		fail(w, http.StatusBadRequest, "invalid", "category is one of "+strings.Join(logstore.Categories, ", "))
		return q, false
	}
	if !who(r).Can(area, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+area+":read")
		return q, false
	}
	// Who signed in and who changed what: administrators and auditors.
	if (q.Category == "audit" || q.Category == "identity") && !mayReadAudit(who(r)) {
		fail(w, http.StatusForbidden, "forbidden", "the "+q.Category+" log is for administrators and auditors")
		return q, false
	}
	if s.Logs == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no log store")
		return q, false
	}
	ms := func(k string) (time.Time, bool) {
		x := v.Get(k)
		if x == "" {
			return time.Time{}, true
		}
		n, err := strconv.ParseInt(x, 10, 64)
		return time.UnixMilli(n), err == nil
	}
	var ok1, ok2 bool
	q.From, ok1 = ms("from")
	q.To, ok2 = ms("to")
	if rg := v.Get("range"); rg != "" {
		d, err := time.ParseDuration(rg)
		if err != nil || d <= 0 {
			ok1 = false
		} else {
			q.To, q.From = time.Now(), time.Now().Add(-d)
		}
	}
	if !ok1 || !ok2 {
		fail(w, http.StatusBadRequest, "invalid", "from and to are unix milliseconds; range a duration such as 24h")
		return q, false
	}
	if n, err := strconv.Atoi(v.Get("limit")); err == nil {
		q.Limit = n
	}
	return q, true
}

func (s *Server) logsFind(w http.ResponseWriter, r *http.Request) {
	q, ok := s.logQuery(w, r)
	if !ok {
		return
	}
	recs, next, err := s.Logs.Find(r.Context(), q)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	if recs == nil {
		recs = []logstore.Record{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": recs, "next": next})
}

func (s *Server) logsHistogram(w http.ResponseWriter, r *http.Request) {
	q, ok := s.logQuery(w, r)
	if !ok {
		return
	}
	step := time.Duration(0)
	if v := r.URL.Query().Get("step"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second {
			fail(w, http.StatusBadRequest, "invalid", "step is a duration of a second or more")
			return
		}
		step = d
	}
	h, err := s.Logs.Histogram(r.Context(), q, step, r.URL.Query().Get("by"))
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, logstore.ErrCategory) {
			code = http.StatusNotFound
		}
		fail(w, code, "invalid", err.Error())
		return
	}
	if h == nil {
		h = []logstore.Bucket{}
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) logsStats(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can(SystemArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+SystemArea+":read")
		return
	}
	if s.Logs == nil {
		writeJSON(w, http.StatusOK, []logstore.Stats{})
		return
	}
	writeJSON(w, http.StatusOK, s.Logs.Stats())
}

// logsTop counts the records by ?field= (src, dst, dport, sport, rule,
// action, proto, source, severity, in, out) and answers the ?n= (10)
// most frequent values.
func (s *Server) logsTop(w http.ResponseWriter, r *http.Request) {
	q, ok := s.logQuery(w, r)
	if !ok {
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	top, err := s.Logs.Top(r.Context(), q, r.URL.Query().Get("field"), n)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, top)
}

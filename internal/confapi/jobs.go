package confapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/noahzmr/testudo/internal/jobs"
)

// The node's long tasks (ADR 0012). Everyone sees the jobs they started;
// readers of a job's area see the others, and its writers may cancel them.

// mayRead reports whether the caller may see the job.
func mayRead(id Identity, j jobs.Job) bool {
	return j.Actor == id.Name || j.Area == "" && id.Can(SystemArea, "read") || j.Area != "" && id.Can(j.Area, "read")
}

func (s *Server) jobsList(w http.ResponseWriter, r *http.Request) {
	if s.Jobs == nil {
		writeJSON(w, http.StatusOK, []jobs.Job{})
		return
	}
	q := r.URL.Query()
	f := jobs.Filter{Kind: q.Get("kind"), State: jobs.State(q.Get("state"))}
	if q.Get("mine") == "1" {
		f.Actor = who(r).Name
	}
	if v := q.Get("since"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			fail(w, http.StatusBadRequest, "invalid", "since is a duration such as 10m")
			return
		}
		f.Since = time.Now().Add(-d)
	}
	id := who(r)
	out := []jobs.Job{}
	for _, j := range s.Jobs.List(f) {
		if mayRead(id, j) {
			out = append(out, j)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) job(r *http.Request) (jobs.Job, int, string) {
	if s.Jobs == nil {
		return jobs.Job{}, http.StatusNotFound, "no such job"
	}
	j, err := s.Jobs.Get(r.PathValue("id"))
	if err != nil || !mayRead(who(r), j) {
		return jobs.Job{}, http.StatusNotFound, "no such job"
	}
	return j, 0, ""
}

func (s *Server) jobGet(w http.ResponseWriter, r *http.Request) {
	j, code, msg := s.job(r)
	if code != 0 {
		fail(w, code, "not_found", msg)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

// jobCancel stops a running job: the one who started it, or a writer of
// its area.
func (s *Server) jobCancel(w http.ResponseWriter, r *http.Request) {
	j, code, msg := s.job(r)
	if code != 0 {
		fail(w, code, "not_found", msg)
		return
	}
	id := who(r)
	area := j.Area
	if area == "" {
		area = SystemArea
	}
	if j.Actor != id.Name && !id.Can(area, "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+area+":write to stop another's job")
		return
	}
	j, err := s.Jobs.Cancel(j.ID)
	switch {
	case errors.Is(err, jobs.ErrFinished):
		fail(w, http.StatusConflict, "finished", err.Error())
	case errors.Is(err, jobs.ErrNotCancellable):
		fail(w, http.StatusConflict, "not_cancellable", err.Error())
	case err != nil:
		fail(w, http.StatusNotFound, "not_found", err.Error())
	default:
		writeJSON(w, http.StatusOK, j)
	}
}

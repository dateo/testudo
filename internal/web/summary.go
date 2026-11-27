package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/mailer"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/overview"
)

// The morning summary (docs/decisions/0021-overview-dashboards.md): once a
// day, at the node settings' "Send at", what the Overview says: its one
// green line when all is quiet, else what needs attention, then the four
// figures and the first entries of its lists. By mail, by webhook (a JSON
// POST whose text field chat tools show), or both. The cluster's leader
// sends it, so a cluster sends one. A summary missed by more than
// summaryWindow (the node was down) is not sent late.

const summaryWindow = 30 * time.Minute

// summary is one morning summary.
type summary struct {
	Subject   string              `json:"subject"`
	Text      string              `json:"text"`
	Quiet     bool                `json:"quiet"`
	Attention []overview.Item     `json:"attention"`
	KPIs      []overview.KPIValue `json:"kpis"`
	Generated time.Time           `json:"generated"`
}

// buildSummary answers the Overview for the last 24 hours and writes it
// as a summary.
func (s *Server) buildSummary(ctx context.Context, now time.Time, loc *time.Location) (summary, error) {
	defs := s.overviewDefs()
	if s.ovErr != nil {
		return summary{}, s.ovErr
	}
	d, ok := defs["home"]
	if !ok {
		return summary{}, errors.New("no Overview definition")
	}
	oc := &ovCtx{s: s}
	a := overview.Build(d, oc.sources(), overview.Env{Ctx: ctx, Range: "24h", From: now.Add(-24 * time.Hour), To: now})
	return writeSummary(a, now.In(loc), nodeName()), nil
}

func nodeName() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "Testudo"
	}
	return h
}

// writeSummary turns an Overview answer into the summary's words.
func writeSummary(a overview.Answer, at time.Time, node string) summary {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, %s\n\n", node, at.Format("Monday 2 January, 15:04"))
	sum := summary{Quiet: a.Quiet || len(a.Attention) == 0, Attention: a.Attention, KPIs: a.KPIs, Generated: at}
	mark := map[string]string{"bad": "!!", "warn": "! ", "info": "- ", "ok": "ok"}
	if sum.Quiet {
		normal := a.Def.Normal
		if normal == "" {
			normal = "All normal"
		}
		sum.Subject = "Testudo: " + strings.ToLower(normal[:1]) + normal[1:]
		fmt.Fprintf(&b, "%s.\n", strings.TrimSuffix(normal, "."))
	} else {
		n := len(a.Attention)
		sum.Subject = fmt.Sprintf("Testudo: %s your attention", plural(n, "thing needs", "things need"))
		b.WriteString("Needs your attention:\n")
		for _, it := range a.Attention {
			fmt.Fprintf(&b, "  %s %s\n", mark[it.Severity], it.Text)
		}
	}
	if len(a.KPIs) > 0 {
		b.WriteString("\n")
		for _, k := range a.KPIs {
			v := k.Value
			if k.Unit != "" {
				v += " " + k.Unit
			}
			line := fmt.Sprintf("%s: %s", k.Label, v)
			if k.Foot != "" {
				line += " (" + k.Foot + ")"
			}
			b.WriteString(line + "\n")
		}
	}
	// The lists of the page, five entries each.
	for _, row := range a.Rows {
		for _, p := range row {
			if p.Kind != "list" || p.State != "ok" {
				continue
			}
			var data struct {
				Items []overview.Item `json:"items"`
			}
			if raw, err := json.Marshal(p.Data); err != nil || json.Unmarshal(raw, &data) != nil || len(data.Items) == 0 {
				continue
			}
			fmt.Fprintf(&b, "\n%s:\n", p.Title)
			for i, it := range data.Items {
				if i == 5 {
					fmt.Fprintf(&b, "  and %d more\n", len(data.Items)-5)
					break
				}
				line := it.Text
				if it.Context != "" {
					line += " (" + it.Context + ")"
				}
				fmt.Fprintf(&b, "  %s %s\n", mark[it.Severity], line)
			}
		}
	}
	sum.Text = b.String()
	return sum
}

// summaryLocation is the node settings' time zone, else the host's.
func summaryLocation(ns *model.NodeSettings) *time.Location {
	if ns != nil && ns.TimeZone != "" {
		if loc, err := time.LoadLocation(ns.TimeZone); err == nil {
			return loc
		}
	}
	return time.Local
}

// summaryDue reports whether the summary is due at now: today's "Send
// at" has passed by less than summaryWindow and today's was not sent.
func summaryDue(at string, now time.Time, lastSent string) bool {
	t, err := time.ParseInLocation("15:04", at, now.Location())
	if err != nil {
		return false
	}
	due := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
	return !now.Before(due) && now.Before(due.Add(summaryWindow)) && lastSent != now.Format("2006-01-02")
}

// summaryLoop looks once a minute whether the summary is due.
func (s *Server) summaryLoop(ctx context.Context) {
	dir := s.Engine.Config().StorageDir
	if dir == "" {
		return
	}
	lastFile := filepath.Join(dir, "summary.last")
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		ns := s.Engine.NodeSettings()
		if ns == nil || ns.SummaryAt == "" || !s.Engine.LeadsCluster() {
			continue
		}
		loc := summaryLocation(ns)
		now := time.Now().In(loc)
		last, _ := os.ReadFile(lastFile)
		if !summaryDue(ns.SummaryAt, now, strings.TrimSpace(string(last))) {
			continue
		}
		// Written first: a summary that fails is not sent again every
		// minute; the failure is logged.
		if err := os.WriteFile(lastFile, []byte(now.Format("2006-01-02")+"\n"), 0o640); err != nil {
			log.Printf("summary: %v", err)
			continue
		}
		sum, err := s.buildSummary(ctx, now, loc)
		if err != nil {
			log.Printf("summary: %v", err)
			continue
		}
		for _, r := range s.deliverSummary(ctx, ns, sum) {
			if r.Error != "" {
				log.Printf("summary: %s: %s", r.Via, r.Error)
			} else {
				log.Printf("summary: sent by %s", r.Via)
			}
		}
	}
}

// delivery is how one way of sending went.
type delivery struct {
	Via   string `json:"via"`
	Error string `json:"error,omitempty"`
}

// deliverSummary sends the summary every way the settings name.
func (s *Server) deliverSummary(ctx context.Context, ns *model.NodeSettings, sum summary) []delivery {
	var out []delivery
	if len(ns.SummaryMailTo) > 0 {
		d := delivery{Via: "mail"}
		if err := s.mailSummary(ns, sum); err != nil {
			d.Error = err.Error()
		}
		out = append(out, d)
	}
	if ns.SummaryWebhook != "" {
		d := delivery{Via: "webhook"}
		if err := s.postSummary(ctx, ns, sum); err != nil {
			d.Error = err.Error()
		}
		out = append(out, d)
	}
	return out
}

func (s *Server) mailSummary(ns *model.NodeSettings, sum summary) error {
	password := ""
	if ns.SummaryMailCredential.ID != "" {
		v, _, err := s.Engine.CredentialAuth(ns.SummaryMailCredential)
		if err != nil {
			return err
		}
		password = v
	}
	c, err := mailer.Open(ns.SummaryMailServer, ns.SummaryMailUser, password)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(ns.SummaryMailFrom); err != nil {
		return err
	}
	for _, to := range ns.SummaryMailTo {
		if err := c.Rcpt(to); err != nil {
			return fmt.Errorf("%s: %w", to, err)
		}
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	fmt.Fprintf(wc, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s",
		ns.SummaryMailFrom, strings.Join(ns.SummaryMailTo, ", "), mime.QEncoding.Encode("utf-8", sum.Subject),
		sum.Generated.Format(time.RFC1123Z), strings.ReplaceAll(sum.Text, "\n", "\r\n"))
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func (s *Server) postSummary(ctx context.Context, ns *model.NodeSettings, sum summary) error {
	body, _ := json.Marshal(sum)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ns.SummaryWebhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "testudo-summary")
	if ns.SummaryWebhookCredential.ID != "" {
		tok, auth, err := s.Engine.CredentialAuth(ns.SummaryWebhookCredential)
		if err != nil {
			return err
		}
		presentAuth(req, tok, auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("the webhook answered %s", resp.Status)
	}
	return nil
}

// presentAuth puts a credential on a request the way its type says.
func presentAuth(req *http.Request, tok string, a intel.Auth) {
	switch a.Kind {
	case "basic":
		req.SetBasicAuth(a.User, tok)
	case "header":
		req.Header.Set(a.Header, tok)
	case "query":
		q := req.URL.Query()
		q.Set(a.Param, tok)
		req.URL.RawQuery = q.Encode()
	default:
		req.Header.Set("Authorization", "Bearer "+tok)
	}
}

// handleSummary is GET /api/v1/summary (the summary as it would go out
// now) and POST /api/v1/summary/send (send it now, to try the settings;
// needs settings:write).
func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	ns := s.Engine.NodeSettings()
	loc := summaryLocation(ns)
	sum, err := s.buildSummary(r.Context(), time.Now(), loc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodGet {
		writeJSONResp(w, sum)
		return
	}
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || !rec.principal.Can("settings", "write") {
		http.Error(w, "sending the summary needs settings:write", http.StatusForbidden)
		return
	}
	if ns == nil || (len(ns.SummaryMailTo) == 0 && ns.SummaryWebhook == "") {
		http.Error(w, "the node settings name no mail address and no webhook for the summary", http.StatusConflict)
		return
	}
	res := s.deliverSummary(r.Context(), ns, sum)
	s.auditSummary(rec.user, res)
	writeJSONResp(w, map[string]any{"subject": sum.Subject, "deliveries": res})
}

func (s *Server) auditSummary(user string, res []delivery) {
	var parts []string
	for _, d := range res {
		if d.Error != "" {
			parts = append(parts, d.Via+" failed: "+d.Error)
		} else {
			parts = append(parts, d.Via+" sent")
		}
	}
	var err error
	for _, d := range res {
		if d.Error != "" {
			err = errors.New(d.Error)
		}
	}
	s.Engine.Audit(user, "summary.send", strings.Join(parts, "; "), err)
}

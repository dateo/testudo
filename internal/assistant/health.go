package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/assistant/llm"
)

// The assistant's health (System › Health › Assistant): every link of the
// chain from the node settings that apply here to a model that answers,
// each with what was found and where to change it. It reads; it changes
// nothing. The probe asks the model one short question with one tool,
// on request only.

// Check is one link of the chain.
type Check struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"` // ok, warn, fail, off
	Text  string `json:"text"`
	Link  string `json:"link,omitempty"` // a console route where it is changed
}

// Health is the chain, the use of the last day and the last failure.
type Health struct {
	At        time.Time    `json:"at"`
	Enabled   bool         `json:"enabled"`
	Checks    []Check      `json:"checks"`
	Usage     *HealthUsage `json:"usage,omitempty"`
	LastError *Failure     `json:"last_error,omitempty"`
	Probe     *Probe       `json:"probe,omitempty"`
}

// HealthUsage is what the site asked of the assistant.
type HealthUsage struct {
	TurnsHour, TurnsDay, TokensDay, FailedDay int
	TurnsPerHour, TokensPerDay                int
	CloudSpend, CloudBudget                   float64
}

// Failure is the last turn the model could not finish.
type Failure struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

// Probe is one test question's answer.
type Probe struct {
	OK        bool   `json:"ok"`
	Tools     bool   `json:"tools"`
	LatencyMS int64  `json:"latency_ms"`
	Tokens    int    `json:"tokens"`
	Text      string `json:"text"`
}

// failures remembers the last failure of each service.
type failures struct {
	mu   sync.Mutex
	last *Failure
}

func (f *failures) set(msg string, at time.Time) {
	f.mu.Lock()
	f.last = &Failure{At: at, Message: msg}
	f.mu.Unlock()
}

func (f *failures) get() *Failure {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last == nil {
		return nil
	}
	c := *f.last
	return &c
}

// Health checks the chain; probe also asks the model a test question.
func (s *Service) Health(ctx context.Context, probe bool) Health {
	st := s.Settings()
	h := Health{At: s.Now(), Enabled: st.Enabled, LastError: s.failed.get()}
	add := func(id, title, state, text, link string) {
		h.Checks = append(h.Checks, Check{ID: id, Title: title, State: state, Text: text, Link: link})
	}
	// 1. The node settings that apply here.
	switch {
	case st.SettingsID == "":
		add("settings", "Node settings", "fail", "No node settings apply on this node: create them for the node or its site, and switch the assistant on there.", "#/node-settings")
	case st.Endpoint == nil:
		add("settings", "Node settings", "fail", fmt.Sprintf("%s apply on this node (the narrowest scope wins as a whole), and choose no model for the assistant.", st.SettingsName),
			"#/node-settings?open="+url.QueryEscape(st.SettingsID))
	case strings.Contains(st.Off, "switched off in the node settings"):
		add("settings", "Node settings", "fail", fmt.Sprintf("%s apply on this node and have the assistant switched off.", st.SettingsName), "#/node-settings?open="+url.QueryEscape(st.SettingsID))
	default:
		add("settings", "Node settings", "ok", fmt.Sprintf("%s apply on this node and switch the assistant on with %s.", st.SettingsName, st.Endpoint.Name), "#/node-settings?open="+url.QueryEscape(st.SettingsID))
	}
	// 2. The model.
	ep := st.Endpoint
	if ep == nil {
		var names []string
		for _, e := range st.Endpoints {
			names = append(names, fmt.Sprintf("%s (%s)", e.Name, map[bool]string{true: "on", false: "off"}[e.Enabled]))
		}
		text := "No model is chosen. There is no model under Settings › Assistant models yet."
		if len(names) > 0 {
			text = "No model is chosen. Models there: " + strings.Join(names, ", ") + "."
		}
		add("model", "Model", "fail", text, "#/ai-endpoints")
		h.Usage = s.usage(ctx, st)
		return h
	}
	link := "#/ai-endpoints?open=" + url.QueryEscape(ep.ID)
	switch {
	case !ep.Enabled:
		add("model", "Model", "fail", fmt.Sprintf("%s is switched off (Enabled).", ep.Name), link)
	case ep.MayTrain:
		add("model", "Model", "fail", fmt.Sprintf("%s may train on what it is sent and is refused.", ep.Name), link)
	case ep.Location == "cloud" && st.LocalOnly:
		add("model", "Model", "fail", fmt.Sprintf("%s is a cloud model, and the node settings allow local models only.", ep.Name), link)
	case ep.Location == "cloud" && st.CloudBudget <= 0:
		add("model", "Model", "fail", fmt.Sprintf("%s is a cloud model, and no cloud budget is set.", ep.Name), "#/node-settings?open="+url.QueryEscape(st.SettingsID))
	default:
		add("model", "Model", "ok", fmt.Sprintf("%s: %s at %s, %s, size class %s.", ep.Name, ep.Model, ep.URL, ep.Location, or(ep.ModelClass, "small")), link)
	}
	// 3. Its address.
	u, err := url.Parse(ep.URL)
	if err != nil || u.Hostname() == "" {
		add("address", "Address", "fail", fmt.Sprintf("%q is not an address such as http://host:8000/v1.", ep.URL), link)
		h.Usage = s.usage(ctx, st)
		return h
	}
	host := u.Hostname()
	ips, err := net.DefaultResolver.LookupHost(ctx, host)
	switch {
	case err != nil:
		add("address", "Address", "fail", fmt.Sprintf("%s does not resolve on this node: %v.", host, err), link)
	case st.LocalOnly:
		if err := privateHost(host); err != nil {
			add("address", "Address", "fail", err.Error()+".", link)
		} else {
			add("address", "Address", "ok", fmt.Sprintf("%s is %s, a local address (local-only mode).", host, strings.Join(ips, ", ")), link)
		}
	default:
		add("address", "Address", "ok", fmt.Sprintf("%s is %s.", host, strings.Join(ips, ", ")), link)
	}
	// 4. Does it answer?
	add(s.reach(ctx, st))
	h.Usage = s.usage(ctx, st)
	if probe {
		h.Probe = s.probe(ctx, st)
	}
	return h
}

// reach asks the endpoint for its models.
func (s *Service) reach(ctx context.Context, st Settings) (id, title, state, text, link string) {
	ep := st.Endpoint
	id, title, link = "reach", "Reachable", "#/ai-endpoints?open="+url.QueryEscape(ep.ID)
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(ep.URL, "/")+"/models", nil)
	if err != nil {
		return id, title, "fail", err.Error(), link
	}
	if st.Key != "" {
		req.Header.Set("Authorization", "Bearer "+st.Key)
	}
	began := time.Now()
	res, err := httpClient(6 * time.Second).Do(req)
	ms := time.Since(began).Milliseconds()
	if err != nil {
		msg := err.Error()
		if ctx.Err() != nil || strings.Contains(msg, "Timeout") || strings.Contains(msg, "deadline") {
			msg = "no answer within 6 s: a firewall on the way, or nothing listens there"
		}
		return id, title, "fail", fmt.Sprintf("%s/models from this node: %s.", ep.URL, msg), link
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return id, title, "fail", fmt.Sprintf("The endpoint refused the key (HTTP %d): check the credential of %s.", res.StatusCode, ep.Name), link
	case res.StatusCode >= 300:
		return id, title, "fail", fmt.Sprintf("The endpoint answered HTTP %d to %s/models.", res.StatusCode, ep.URL), link
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(body, &list)
	var ids []string
	found := false
	for _, m := range list.Data {
		ids = append(ids, m.ID)
		found = found || m.ID == ep.Model
	}
	if len(ids) > 0 && !found {
		return id, title, "warn", fmt.Sprintf("It answers in %d ms but does not offer %s; it offers %s.", ms, ep.Model, strings.Join(ids, ", ")), link
	}
	return id, title, "ok", fmt.Sprintf("It answers in %d ms and offers %s.", ms, or(strings.Join(ids, ", "), ep.Model)), link
}

// probe asks one short question with one tool the model must call.
func (s *Service) probe(ctx context.Context, st Settings) *Probe {
	p := &Probe{}
	if !st.Enabled {
		p.Text = "Not asked: " + or(st.Off, "the assistant is off") + "."
		return p
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	tool := llm.Tool{Type: "function", Function: llm.FunctionDef{Name: "report", Description: "Report the word you were asked for.",
		Parameters: json.RawMessage(`{"type":"object","properties":{"word":{"type":"string"}},"required":["word"],"additionalProperties":false}`)}}
	began := time.Now()
	resp, err := s.client(st).Complete(ctx, llm.Request{Model: st.Endpoint.Model, Temperature: 0, MaxTokens: 200,
		Messages: []llm.Message{{Role: "system", Content: "You are a health check. Call report with the word the user gives."}, {Role: "user", Content: "The word is testudo."}},
		Tools:    []llm.Tool{tool}, ToolChoice: "required"}, nil)
	p.LatencyMS = time.Since(began).Milliseconds()
	if err != nil {
		p.Text = modelError(st, err)
		s.failed.set(p.Text, s.Now())
		return p
	}
	p.Tokens = resp.Usage.PromptTokens + resp.Usage.CompletionTokens
	for _, tc := range resp.Message.ToolCalls {
		if tc.Function.Name == "report" && strings.Contains(strings.ToLower(tc.Function.Arguments), "testudo") {
			p.OK, p.Tools = true, true
		}
	}
	switch {
	case p.Tools:
		p.Text = fmt.Sprintf("It answered in %d ms and called the tool as asked (%d tokens).", p.LatencyMS, p.Tokens)
	case strings.TrimSpace(resp.Message.Content) != "":
		p.OK = true
		p.Text = fmt.Sprintf("It answered in %d ms, but with text instead of the tool: documentation answers work, checks and proposals need a model that calls tools (vLLM: --enable-auto-tool-choice and a tool parser).", p.LatencyMS)
	default:
		p.Text = fmt.Sprintf("It answered in %d ms with nothing.", p.LatencyMS)
	}
	return p
}

// usage is the site's use of the last hour and day.
func (s *Service) usage(ctx context.Context, st Settings) *HealthUsage {
	su, ok := s.Store.(interface {
		AssistantSiteUsage(ctx context.Context, site string, since time.Time) (turns, tokens, failed int, err error)
	})
	if !ok || s.Store == nil {
		return nil
	}
	now := s.Now()
	u := &HealthUsage{TurnsPerHour: st.TurnsPerHour, TokensPerDay: st.TokensPerDay, CloudBudget: st.CloudBudget}
	if u.TurnsPerHour <= 0 {
		u.TurnsPerHour = 60
	}
	if u.TokensPerDay <= 0 {
		u.TokensPerDay = 400000
	}
	u.TurnsHour, _, _, _ = su.AssistantSiteUsage(ctx, st.Site, now.Add(-time.Hour))
	u.TurnsDay, u.TokensDay, u.FailedDay, _ = su.AssistantSiteUsage(ctx, st.Site, now.Add(-24*time.Hour))
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	u.CloudSpend, _ = s.Store.AssistantCloudSpend(ctx, st.Site, month)
	return u
}

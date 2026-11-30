package engine

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/docs"
	"github.com/noahzmr/testudo/internal/a2ui"
	"github.com/noahzmr/testudo/internal/anomaly"
	"github.com/noahzmr/testudo/internal/assistant"
	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/diagnose"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// The assistant (docs/decisions/0034-ai-assistant.md): the service is
// built on first use (indexing the documentation takes a moment), reads
// the node settings and the endpoint they name, and stops its running
// turns when it is switched off.
type assistantState struct {
	once sync.Once
	svc  *assistant.Service
	err  error
}

// AssistantStatus is what the console shows of the assistant.
type AssistantStatus struct {
	Enabled   bool   `json:"enabled"`
	Off       string `json:"off,omitempty"`
	Endpoint  string `json:"endpoint,omitempty"`
	Location  string `json:"location,omitempty"`
	Class     string `json:"model_class,omitempty"`
	LocalOnly bool   `json:"local_only,omitempty"`
	// The node settings that apply on this node (the narrowest scope wins
	// as a whole): where the assistant is switched on for it.
	SettingsID   string `json:"settings_id,omitempty"`
	SettingsName string `json:"settings_name,omitempty"`
}

// assistantSettings are the node settings' assistant fields and the
// endpoint they name, as they apply to this node.
func (e *Engine) assistantSettings() assistant.Settings {
	out := assistant.Settings{Off: "No model is set up for the assistant."}
	if e.conf.store == nil {
		return out
	}
	st := e.conf.store.Current()
	if st == nil {
		return out
	}
	site, node := e.locate(st)
	out.Site = site
	for _, o := range st.List(model.KindAIEndpoint) {
		out.Endpoints = append(out.Endpoints, *o.(*model.AIEndpoint))
	}
	ns := nodeSettings(st, site, node)
	if ns != nil {
		out.SettingsID, out.SettingsName = ns.ID, ns.Name
	}
	if ns == nil || ns.AssistantEndpoint.ID == "" {
		return out
	}
	out.LocalOnly, out.TurnsPerHour, out.TokensPerDay = ns.AssistantLocalOnly, ns.AssistantTurnsPerHour, ns.AssistantTokensPerDay
	out.CloudBudget, out.RetentionDays, out.AuditText = ns.AssistantCloudBudget, ns.AssistantRetentionDays, ns.AssistantAuditText
	o, ok := st.Get(model.KindAIEndpoint, ns.AssistantEndpoint.ID)
	if !ok {
		out.Off = "The assistant's model is no longer in the configuration."
		return out
	}
	ep := *o.(*model.AIEndpoint)
	out.Endpoint = &ep
	switch {
	case !ns.AssistantEnabled:
		out.Off = "The assistant is switched off in the node settings."
	case !ep.Enabled:
		out.Off = fmt.Sprintf("The model %s is disabled.", ep.Name)
	case ep.MayTrain:
		out.Off = fmt.Sprintf("The model %s may train on what it is sent and is refused.", ep.Name)
	default:
		out.Enabled, out.Off = true, ""
	}
	if ep.Credential.ID != "" && e.conf.secrets.Dir != "" {
		if v, err := e.conf.secrets.Get(credName(ep.Credential.ID)); err == nil {
			out.Key = strings.TrimSpace(string(v))
		}
	}
	return out
}

// assistantService is the service, built on first use.
func (e *Engine) assistantService() (*assistant.Service, error) {
	a := &e.assistant
	a.once.Do(func() {
		lib, err := assistant.NewLibrary(docs.Bundle)
		if err != nil {
			a.err = err
			return
		}
		cat, err := a2ui.Dateo()
		if err != nil {
			a.err = err
			return
		}
		svc, err := assistant.New(lib, cat)
		if err != nil {
			a.err = err
			return
		}
		svc.Settings, svc.Store = e.assistantSettings, e.store
		svc.Objects = e.assistantObjects
		svc.Reads = e.assistantReads()
		svc.Audit = func(actor, op, args string, err error) { e.Audit(actor, op, args, err) }
		a.svc = svc
	})
	return a.svc, a.err
}

// AssistantStatus says whether the assistant can be asked here.
func (e *Engine) AssistantStatus() AssistantStatus {
	st := e.assistantSettings()
	out := AssistantStatus{Enabled: st.Enabled, Off: st.Off, LocalOnly: st.LocalOnly}
	if st.Endpoint != nil {
		out.Endpoint, out.Location, out.Class = st.Endpoint.Name, st.Endpoint.Location, st.Endpoint.ModelClass
	}
	out.SettingsID, out.SettingsName = st.SettingsID, st.SettingsName
	return out
}

// AssistantHealth checks the assistant's chain on this node (System ›
// Health › Assistant); probe also asks the model a test question.
func (e *Engine) AssistantHealth(ctx context.Context, probe bool) (assistant.Health, error) {
	svc, err := e.assistantService()
	if err != nil {
		return assistant.Health{}, err
	}
	return svc.Health(ctx, probe), nil
}

// AssistantAsk answers a question (ADR 0034).
func (e *Engine) AssistantAsk(ctx context.Context, p assistant.Principal, conv string, q assistant.Question, emit func(assistant.Event)) (storage.AssistantTurn, error) {
	svc, err := e.assistantService()
	if err != nil {
		return storage.AssistantTurn{}, err
	}
	if e.store == nil {
		return storage.AssistantTurn{}, fmt.Errorf("no database on this node")
	}
	return svc.Ask(ctx, p, conv, q, emit)
}

// AssistantConversations are a person's conversations.
func (e *Engine) AssistantConversations(ctx context.Context, owner string) ([]storage.AssistantConversation, error) {
	return e.store.AssistantConversations(ctx, owner, 50)
}

// AssistantConversation is one of a person's conversations.
func (e *Engine) AssistantConversation(ctx context.Context, id, owner string) (storage.AssistantConversation, []storage.AssistantTurn, error) {
	return e.store.AssistantConversation(ctx, id, owner)
}

// AssistantProposal is one of a person's proposals (slice 4).
func (e *Engine) AssistantProposal(ctx context.Context, id, owner string) (storage.AssistantProposal, error) {
	if e.store == nil {
		return storage.AssistantProposal{}, fmt.Errorf("no database on this node")
	}
	return e.store.AssistantProposalOf(ctx, id, owner)
}

// DecideAssistantProposal accepts or dismisses one of a person's proposals,
// once, with the hash they were shown, and audits it.
func (e *Engine) DecideAssistantProposal(ctx context.Context, actor, id, owner, hash, status, changeset string) error {
	if e.store == nil {
		return fmt.Errorf("no database on this node")
	}
	err := e.store.DecideAssistantProposal(ctx, id, owner, hash, status, changeset, time.Now())
	e.Audit(actor, "assistant_proposal_"+status, fmt.Sprintf(`{"proposal":%q,"hash":%q,"changeset":%q}`, id, hash, changeset), err)
	return err
}

// DeleteAssistantConversation deletes one of a person's conversations.
func (e *Engine) DeleteAssistantConversation(ctx context.Context, id, owner string) error {
	return e.store.DeleteAssistantConversation(ctx, id, owner)
}

// startAssistant ends running turns when the assistant is switched off
// and removes conversations past their retention, hourly.
func (e *Engine) startAssistant(ctx context.Context) {
	if e.conf.store == nil || e.store == nil {
		return
	}
	events, cancel := e.conf.store.Subscribe(16)
	go func() {
		defer cancel()
		tick := time.NewTicker(time.Hour)
		defer tick.Stop()
		prune := func() {
			days := e.assistantSettings().RetentionDays
			if days <= 0 {
				days = 30
			}
			if err := e.store.PruneAssistant(ctx, time.Now().AddDate(0, 0, -days)); err != nil {
				log.Printf("assistant: %v", err)
			}
		}
		prune()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				prune()
			case ev := <-events:
				for _, c := range ev.Changes {
					if c.Kind == model.KindNodeSettings || c.Kind == model.KindAIEndpoint {
						if svc := e.assistant.svc; svc != nil && !e.assistantSettings().Enabled {
							svc.StopAll()
						}
						break
					}
				}
			}
		}
	}()
}

// assistantObjects finds objects of a kind by name for the person asking
// (find_page): exact names first, then names that contain it. Each object
// is decided as the person, narrowed by what the kind shows to AI
// (authz.DecideAI); a kind not shown to AI finds nothing.
func (e *Engine) assistantObjects(p assistant.Principal, k model.Kind, name string, max int) []assistant.ObjectHit {
	if e.conf.store == nil {
		return nil
	}
	info, ok := model.Lookup(string(k))
	name = strings.ToLower(strings.TrimSpace(name))
	if !ok || name == "" {
		return nil
	}
	st := e.conf.store.Current()
	siteOf := func(node string) string {
		if n, ok := st.Get(model.KindClusterNode, node); ok {
			return n.(*model.ClusterNode).Site.ID
		}
		return ""
	}
	feature := authz.Feature{Name: "assistant", MaxRisk: "high"}
	var exact, partial []assistant.ObjectHit
	for _, obj := range st.List(k) {
		m := obj.GetMeta()
		n := strings.ToLower(m.Name)
		if n != name && !strings.Contains(n, name) {
			continue
		}
		req := authz.Request{Resource: info.Desc.Perm, Action: "view", Scope: m.Scope, Object: obj, Principal: p.Name}
		if !authz.DecideAI(p.Perms, feature, info, req, siteOf).Allow {
			continue
		}
		hit := assistant.ObjectHit{Kind: k, ID: m.ID, Name: m.Name}
		if n == name {
			exact = append(exact, hit)
		} else {
			partial = append(partial, hit)
		}
	}
	out := append(exact, partial...)
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// assistantReads are the node's read paths for the troubleshooting tools
// (ADR 0034, slice 3): the same functions as the console's routes.
func (e *Engine) assistantReads() *assistant.Reads {
	r := &assistant.Reads{
		Where:     e.locate,
		Protected: e.ProtectedTCPPorts,
		Cluster:   e.ClusterTCPPorts,
		Diagnose:  e.Diagnose,
		Log: func(n int) []diagnose.LogRecord {
			var out []diagnose.LogRecord
			for _, l := range e.FirewallLog(n) {
				out = append(out, diagnose.LogRecord{Time: l.Time, Src: l.Src, Dst: l.Dst, Proto: l.Proto, DstPort: int(l.DstPort), Action: l.Action, Rule: l.Rule, RuleID: l.RuleID})
			}
			return out
		},
	}
	if e.conf.store != nil {
		r.State = e.conf.store.Current
		r.Preview = e.conf.store.Preview
	}
	r.DynamicDNS = e.DynamicDNSStatus
	if e.conf.apply != nil {
		r.Plan = func(ctx context.Context, actor string, ops []confstore.Op) error {
			_, _, err := e.conf.apply.Plan(ctx, actor, ops)
			return err
		}
	}
	r.NACImpact = func(st *confstore.State) ([]assistant.NACChange, error) {
		im, err := e.NACImpactOf(st)
		if err != nil {
			return nil, err
		}
		out := make([]assistant.NACChange, 0, len(im))
		for _, c := range im {
			out = append(out, assistant.NACChange{MAC: c.MAC, From: c.From, To: c.To, Accept: c.Accept})
		}
		return out, nil
	}
	if d := e.Anomalies(); d != nil {
		r.Anomalies = func() []anomaly.Anomaly { return d.List("") }
	}
	return r
}

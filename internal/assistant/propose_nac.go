package assistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/nac"
	"github.com/noahzmr/testudo/internal/storage"
)

// NACChange is one session a candidate configuration would answer
// differently (the engine's NAC impact preview).
type NACChange struct {
	MAC, From, To string
	Accept        bool
}

var ouiRe = regexp.MustCompile(`^[0-9a-f]{2}:[0-9a-f]{2}:[0-9a-f]{2}$`)

// proposeNACTool drafts a network access policy (slice 5): what it
// matches, what a match does, and where it stands; a VLAN without a role
// gets a new role. It is checked like a rule proposal, and the NAC plan
// must compile; its impact is the sessions the change would answer
// differently.
func proposeNACTool(s *Service) Tool {
	feature := authz.Feature{Name: "assistant", MaxRisk: "high", MayPropose: true}
	return Tool{
		Name: "propose_nac_policy",
		Description: "Draft a network access (NAC) policy for the person to review; nothing changes until they add it to a change set and commit. Match devices by MAC prefix (OUI such as 00:1b:4f), " +
			"host or host group, device kind, user group, SSID or method; give a role by name, or a VLAN (a new role is drafted when none has it, in the zone you name), or reject, registration or quarantine.",
		Params: json.RawMessage(`{"type":"object","properties":{` +
			`"result":{"type":"string","enum":["role","reject","registration","quarantine"]},` +
			`"role":{"type":"string","description":"An existing role's name"},"vlan":{"type":"integer","minimum":1,"maximum":4094,"description":"A VLAN; the role that has it, or a new one"},` +
			`"zone":{"type":"string","description":"The zone of a new role"},` +
			`"ouis":{"type":"array","items":{"type":"string"}},"hosts":{"type":"array","items":{"type":"string"},"description":"Hosts or host groups by name"},` +
			`"device_kinds":{"type":"array","items":{"type":"string"}},"groups":{"type":"array","items":{"type":"string"},"description":"User groups by name"},` +
			`"ssids":{"type":"array","items":{"type":"string"}},"methods":{"type":"array","items":{"type":"string","enum":["eap-tls","mab","peap","ttls"]}},` +
			`"name":{"type":"string"},"description":{"type":"string"},"before":{"type":"string","description":"An existing policy this one must come before"}},` +
			`"required":["result"],"additionalProperties":false}`),
		Resource: "nac.nac_policy", Action: "view", Sensitivity: "none", Risk: "high", Intents: []string{"propose"}, TextArgs: []string{"description"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct {
				Result, Role, Zone, Name, Description, Before string
				VLAN                                          int
				OUIs, Hosts, Groups, SSIDs, Methods           []string
				DeviceKinds                                   []string `json:"device_kinds"`
			}
			if err := json.Unmarshal(args, &a); err != nil {
				return Result{}, fmt.Errorf("propose_nac_policy: %v", err)
			}
			r := s.Reads
			if r == nil || r.State == nil || r.Preview == nil {
				return Result{}, fmt.Errorf("proposals need the configuration model, which this node does not have")
			}
			st := r.State()
			res := newResolver(st, t)
			var problems []string
			p := &model.NACPolicy{Meta: model.Meta{Name: a.Name, Description: cut(strings.TrimSpace(a.Description), 300), Scope: model.ScopeGlobal}, Enabled: true, Result: a.Result}
			for _, o := range a.OUIs {
				o = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(o), "-", ":"))
				if len(o) > 8 {
					o = o[:8]
				}
				if !ouiRe.MatchString(o) {
					problems = append(problems, fmt.Sprintf("%q is no MAC prefix; give the first three bytes such as 00:1b:4f", o))
					continue
				}
				p.When.OUIs = append(p.When.OUIs, o)
			}
			for _, h := range a.Hosts {
				e, near := res.byName(h, model.KindHost, model.KindHostGroup)
				if e == nil {
					problems = append(problems, fmt.Sprintf("no host or host group called %q%s", h, hint(near, nil)))
					continue
				}
				p.When.Hosts = append(p.When.Hosts, model.ObjRef{ID: e.GetMeta().ID})
			}
			for _, d := range a.DeviceKinds {
				e, near := res.byName(d, model.KindDeviceClass)
				if e == nil {
					problems = append(problems, fmt.Sprintf("no device kind called %q%s", d, hint(near, res.namesOf(model.KindDeviceClass))))
					continue
				}
				p.When.DeviceKind = append(p.When.DeviceKind, model.Ref[model.DeviceClass]{ID: e.GetMeta().ID})
			}
			for _, g := range a.Groups {
				e, near := res.byName(g, model.KindGroup)
				if e == nil {
					problems = append(problems, fmt.Sprintf("no user group called %q%s", g, hint(near, nil)))
					continue
				}
				p.When.Groups = append(p.When.Groups, model.Ref[model.Group]{ID: e.GetMeta().ID})
			}
			p.When.SSIDs, p.When.Methods = a.SSIDs, a.Methods
			if len(p.When.OUIs)+len(p.When.Hosts)+len(p.When.DeviceKind)+len(p.When.Groups)+len(p.When.SSIDs)+len(p.When.Methods) == 0 && len(problems) == 0 {
				problems = append(problems, "the policy matches everything: name what it is for (MAC prefixes, hosts, device kinds, groups, SSIDs or methods)")
			}
			// The role: by name, by VLAN, or new.
			var ops []confstore.Op
			var items []proposalItem
			var newRole *model.NACRole
			if a.Result == "role" {
				switch {
				case a.Role != "":
					e, near := res.byName(a.Role, model.KindNACRole)
					if e == nil {
						problems = append(problems, fmt.Sprintf("no role called %q%s", a.Role, hint(near, res.namesOf(model.KindNACRole))))
					} else {
						p.Role = model.Ref[model.NACRole]{ID: e.GetMeta().ID}
					}
				case a.VLAN > 0:
					for _, e := range st.List(model.KindNACRole) {
						role := e.(*model.NACRole)
						for _, v := range role.VLANs {
							if v.VID == a.VLAN && res.visible(e) && p.Role.ID == "" {
								p.Role = model.Ref[model.NACRole]{ID: role.ID}
							}
						}
					}
					if p.Role.ID == "" {
						z, _ := res.zones([]string{a.Zone}, nil)
						if a.Zone == "" || len(z) == 0 {
							problems = append(problems, fmt.Sprintf("no role has VLAN %d; a new one needs a zone: name it%s", a.VLAN, hint(nil, res.namesOf(model.KindZone))))
						} else {
							newRole = &model.NACRole{Meta: model.Meta{ID: confstore.NewID(), Name: res.uniqueOf(model.KindNACRole, fmt.Sprintf("vlan-%d", a.VLAN)), Scope: model.ScopeGlobal,
								Description: fmt.Sprintf("VLAN %d", a.VLAN)}, Zone: z[0], VLANs: []model.NACVLANChoice{{VID: a.VLAN}}}
							p.Role = model.Ref[model.NACRole]{ID: newRole.ID}
						}
					}
				default:
					problems = append(problems, "result role needs a role's name or a VLAN")
				}
			}
			p.Sequence, problems = res.nacSequence(a.Before, problems)
			if p.Name == "" {
				p.Name = res.nacName(a)
			}
			p.Name = res.uniqueOf(model.KindNACPolicy, p.Name)
			if len(problems) > 0 {
				return Result{ForModel: t.data("propose_nac_policy", "Not proposed. Fix and call again, or ask the person:\n- "+strings.Join(problems, "\n- ")), Label: "Drafted a network access policy, which did not check"}, nil
			}
			// Each object is decided as the person.
			check := func(e model.Entity) bool {
				info, _ := model.Lookup(string(e.Kind()))
				d := authz.DecideAI(t.p.Perms, feature, info, authz.Request{Resource: info.Desc.Perm, Action: "create", Scope: model.ScopeGlobal, Object: e, Principal: t.p.Name}, nil)
				if !d.Allow {
					t.denied = append(t.denied, Target{Path: []string{"Policy", "Network access", "A new " + strings.ToLower(info.Desc.Label)}, Perm: info.Desc.Perm, Action: "create"})
				}
				return d.Allow
			}
			if newRole != nil {
				if !check(newRole) {
					return Result{ForModel: t.data("propose_nac_policy", "Not permitted: the person may not create access roles. Say so; propose nothing."), Label: "Not permitted: an access role"}, nil
				}
				obj, _ := json.Marshal(newRole)
				ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindNACRole, ID: newRole.ID, Object: obj})
				items = append(items, proposalItem{Op: "create", Kind: "nac_role", Name: newRole.Name, Fields: [][2]string{{"name", newRole.Name},
					{"zone", res.zoneLabel([]model.Ref[model.Zone]{newRole.Zone})}, {"vlans", fmt.Sprint(a.VLAN)}}})
			}
			if !check(p) {
				return Result{ForModel: t.data("propose_nac_policy", "Not permitted: the person may not create network access policies. Say so; propose nothing."), Label: "Not permitted: a network access policy"}, nil
			}
			p.ID = confstore.NewID()
			obj, _ := json.Marshal(p)
			ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindNACPolicy, ID: p.ID, Object: obj})
			cand, _, err := r.Preview(t.p.Name, ops)
			if err != nil {
				return Result{ForModel: t.data("propose_nac_policy", "Not proposed: it does not validate: "+err.Error()+"\nFix and call again."), Label: "Drafted a network access policy, which did not validate"}, nil
			}
			site, node := "", ""
			if r.Where != nil {
				site, node = r.Where(cand)
			}
			if _, err := nac.Compile(cand, site, node); err != nil {
				return Result{ForModel: t.data("propose_nac_policy", "Not proposed: the network access plan does not compile with it: "+err.Error()), Label: "Drafted a network access policy, which did not compile"}, nil
			}
			dry := false
			if r.Plan != nil {
				if err := r.Plan(ctx, t.p.Name, ops); err != nil {
					return Result{ForModel: t.data("propose_nac_policy", "Not proposed: it fails the dry run: "+err.Error()), Label: "Drafted a network access policy, which failed the dry run"}, nil
				}
				dry = true
			}
			roleName := map[string]string{"reject": "reject", "registration": "send to registration", "quarantine": "quarantine"}[a.Result]
			if a.Result == "role" {
				if newRole != nil {
					roleName = "the new role " + newRole.Name
				} else if e, ok := st.Get(model.KindNACRole, p.Role.ID); ok {
					roleName = "role " + e.GetMeta().Name
				}
			}
			pr := proposal{Title: "Network access policy " + p.Name, Sentence: res.nacSentence(p, roleName), Checked: true, DryRun: dry}
			pr.Items = append(items, proposalItem{Op: "create", Kind: "nac_policy", Name: p.Name, Fields: res.nacFields(p, roleName)})
			pr.Impact = nacImpact(r, cand)
			b, _ := json.Marshal(ops)
			sum := sha256.Sum256(b)
			pr.Hash = hex.EncodeToString(sum[:])
			pr.ID = "proposal:" + p.ID[:8]
			if s.Store != nil {
				if err := s.Store.AddAssistantProposal(context.WithoutCancel(ctx), storage.AssistantProposal{ID: pr.ID, Conv: t.conv, Owner: t.p.UserID, TS: s.Now(),
					Title: pr.Title, Ops: string(b), Hash: pr.Hash}); err != nil {
					return Result{}, err
				}
			}
			t.proposals[pr.ID] = pr
			var out strings.Builder
			fmt.Fprintf(&out, "result %s: checked (validated, the NAC plan compiles%s)\n%s\n", pr.ID, map[bool]string{true: ", rendered and dry-run", false: ""}[dry], pr.Sentence)
			for _, l := range pr.Impact {
				fmt.Fprintf(&out, "impact: %s\n", l)
			}
			out.WriteString("Put the ID in answer.proposal; the person adds it to a change set and commits it.\n")
			return Result{ForModel: t.data("propose_nac_policy", out.String()), IDs: []string{pr.ID}, Label: "Drafted " + pr.Title}, nil
		},
	}
}

func nacImpact(r *Reads, cand *confstore.State) []string {
	if r.NACImpact == nil {
		return []string{"The sessions it would change cannot be previewed on this node."}
	}
	changes, err := r.NACImpact(cand)
	if err != nil {
		return []string{"The sessions it would change could not be previewed: " + err.Error()}
	}
	if len(changes) == 0 {
		return []string{"No current session would be answered differently; devices that match get it when they next authenticate."}
	}
	out := []string{fmt.Sprintf("%d current sessions would be answered differently and re-authenticated:", len(changes))}
	for i, c := range changes {
		if i == 5 {
			out = append(out, fmt.Sprintf("and %d more.", len(changes)-5))
			break
		}
		to := c.To
		if !c.Accept {
			to = "rejected"
		}
		out = append(out, fmt.Sprintf("%s: %s → %s", c.MAC, or(c.From, "?"), to))
	}
	return out
}

func (r resolver) uniqueOf(k model.Kind, n string) string {
	taken := map[string]bool{}
	for _, e := range r.st.List(k) {
		taken[e.GetMeta().Name] = true
	}
	base := n
	for i := 2; taken[n]; i++ {
		n = fmt.Sprintf("%s-%d", base, i)
	}
	return n
}

func (r resolver) nacSequence(before string, problems []string) (int, []string) {
	var seqs []int
	for _, e := range r.st.List(model.KindNACPolicy) {
		seqs = append(seqs, e.(*model.NACPolicy).Sequence)
	}
	sort.Ints(seqs)
	if before == "" {
		if len(seqs) == 0 {
			return 100, problems
		}
		return seqs[len(seqs)-1] + 10, problems
	}
	e, near := r.byName(before, model.KindNACPolicy)
	if e == nil {
		return 0, append(problems, fmt.Sprintf("no policy called %q to come before%s", before, hint(near, nil)))
	}
	at, prev := e.(*model.NACPolicy).Sequence, 0
	for _, s := range seqs {
		if s < at && s > prev {
			prev = s
		}
	}
	if at-prev < 2 {
		return 0, append(problems, fmt.Sprintf("no free place right before %q", before))
	}
	return prev + (at-prev)/2, problems
}

func (r resolver) nacName(a struct {
	Result, Role, Zone, Name, Description, Before string
	VLAN                                          int
	OUIs, Hosts, Groups, SSIDs, Methods           []string
	DeviceKinds                                   []string `json:"device_kinds"`
}) string {
	parts := []string{}
	for _, l := range [][]string{a.Hosts, a.DeviceKinds, a.Groups, a.SSIDs} {
		if len(l) > 0 {
			parts = append(parts, l[0])
			break
		}
	}
	if len(parts) == 0 && len(a.OUIs) > 0 {
		parts = append(parts, "oui-"+a.OUIs[0])
	}
	switch {
	case a.VLAN > 0:
		parts = append(parts, fmt.Sprintf("vlan-%d", a.VLAN))
	case a.Role != "":
		parts = append(parts, a.Role)
	default:
		parts = append(parts, a.Result)
	}
	n := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(strings.Join(parts, "-")), "-"), "-")
	if len(n) > 60 {
		n = n[:60]
	}
	return n
}

func (r resolver) nacMatch(p *model.NACPolicy) string {
	var parts []string
	if len(p.When.OUIs) > 0 {
		parts = append(parts, "MAC prefixes "+strings.Join(p.When.OUIs, ", "))
	}
	if len(p.When.Hosts) > 0 {
		var n []string
		for _, h := range p.When.Hosts {
			if e := findObject(r.st, h.ID); e != nil {
				n = append(n, e.GetMeta().Name)
			}
		}
		parts = append(parts, "hosts "+strings.Join(n, ", "))
	}
	for _, x := range []struct {
		label string
		refs  []string
	}{{"device kinds", deviceKindIDs(p.When.DeviceKind)}, {"groups", groupIDs(p.When.Groups)}} {
		var n []string
		for _, id := range x.refs {
			if e := findObject(r.st, id); e != nil {
				n = append(n, e.GetMeta().Name)
			}
		}
		if len(n) > 0 {
			parts = append(parts, x.label+" "+strings.Join(n, ", "))
		}
	}
	if len(p.When.SSIDs) > 0 {
		parts = append(parts, "SSIDs "+strings.Join(p.When.SSIDs, ", "))
	}
	if len(p.When.Methods) > 0 {
		parts = append(parts, "methods "+strings.Join(p.When.Methods, ", "))
	}
	return strings.Join(parts, "; ")
}

func (r resolver) nacSentence(p *model.NACPolicy, then string) string {
	return fmt.Sprintf("Devices matching %s: %s.", r.nacMatch(p), then)
}

func (r resolver) nacFields(p *model.NACPolicy, then string) [][2]string {
	out := [][2]string{{"name", p.Name}, {"when", r.nacMatch(p)}, {"result", p.Result}, {"then", then}, {"sequence", fmt.Sprint(p.Sequence)}}
	if p.Description != "" {
		out = append(out, [2]string{"description", p.Description})
	}
	return out
}

func deviceKindIDs(refs []model.Ref[model.DeviceClass]) []string {
	var out []string
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return out
}

func groupIDs(refs []model.Ref[model.Group]) []string {
	var out []string
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return out
}

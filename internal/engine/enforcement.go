package engine

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/model"
)

// What is enforced comes from the engine (ADR 0013): a kind is applied,
// pending, failed, not applicable here or stored only, by the stages that
// render it and the parts of the engine that act on it directly.

// Enforcement states.
const (
	EnforcedApplied    = "applied"
	EnforcedPending    = "pending"
	EnforcedFailed     = "failed"
	EnforcedNotHere    = "n/a here"
	EnforcedStoredOnly = "stored only"
)

// consumers are the parts of the engine that act on a kind without a
// stage: their effect needs no apply.
var consumers = map[model.Kind][]string{
	model.KindIntelSource:        {"intelligence"},
	model.KindIPSRuleSource:      {"signature updates"},
	model.KindCredential:         {"credentials"},
	model.KindUser:               {"sign-in and permissions"},
	model.KindGroup:              {"sign-in and permissions"},
	model.KindRole:               {"sign-in and permissions"},
	model.KindSignInSettings:     {"sign-in and permissions"},
	model.KindAPIToken:           {"sign-in and permissions"},
	model.KindWallDisplay:        {"wall displays"},
	model.KindMobileDevice:       {"phone sign-in (device tokens)"},
	model.KindMDMConnection:      {"device posture from an MDM"},
	model.KindNetworkDevice:      {"network devices"},
	model.KindCheckException:     {"network device checks"},
	model.KindFirmwareBaseline:   {"network device checks"},
	model.KindWirelessController: {"access point views"},
	model.KindOIDCProvider:       {"sign-in"},
	model.KindSAMLProvider:       {"sign-in"},
	model.KindLDAPDirectory:      {"sign-in"},
	model.KindRADIUSServer:       {"sign-in"},
	model.KindTACACSServer:       {"sign-in"},
	model.KindRADIUSAcct:         {"user identification"},
	model.KindNACEndpoint:        {"network access decisions"},
	model.KindDeviceMerge:        {"device inventory"},
	model.KindCaptivePortal:      {"guest portal"},
	model.KindVoucherBatch:       {"guest portal"},
	model.KindLogExport:          {"log export"},
	model.KindDynamicDNS:         {"dynamic DNS"},
	model.KindAccessSettings:     {"virtual addresses of access resources"},
	model.KindNodeSettings:       {"node settings"},
	model.KindAIEndpoint:         {"the assistant"},
	model.KindDataDefaults:       {"default data"},
	model.KindScanSchedule:       {"scan schedules"},
	model.KindSNMPProfile:        {"infrastructure discovery"},
	model.KindInfraDiscovery:     {"infrastructure discovery"},
	model.KindDeviceClass:        {"infrastructure map"},
	model.KindFenceDevice:        {"fencing"},
	model.KindSite:               {"cluster"},
	model.KindClusterNode:        {"cluster"},
	model.KindRolloutPolicy:      {"rollouts"},
	model.KindFabric:             {"site fabric"},
	model.KindCertificate:        {"certificates"},
	model.KindGateway:            {"gateway monitor"},
	model.KindPolicySet:          {"policy sets (the rules made from them)"},
	model.KindPolicySetInstance:  {"policy sets (the rules made from them)"},
	model.KindDeviceCertificate:  {"network access (the handshake check)", "device onboarding"},
	model.KindUpdatePolicy:       {"updates"},
}

// storedOnly are kinds nothing acts on yet, with the reason; a kind added
// without wiring fails TestEveryKindIsEnforcedOrStoredOnly.
var storedOnly = map[model.Kind]string{
	model.KindSPIFFESettings: "SPIRE is not started yet (docs/decisions/0051-spiffe-spire-design.md §9)",
}

// KindEnforcement is how one kind is enforced on this node.
type KindEnforcement struct {
	State  string   `json:"state"`
	By     []string `json:"by,omitempty"`
	Detail string   `json:"detail,omitempty"`
}

// ObjectEnforcement is how one object is enforced on this node.
type ObjectEnforcement struct {
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

// EnforcementReport answers GET /api/v1/enforcement.
type EnforcementReport struct {
	Kinds   map[model.Kind]KindEnforcement   `json:"kinds"`
	Objects map[string]ObjectEnforcement     `json:"objects,omitempty"`
	Stages  map[string]confapply.StageStatus `json:"stages,omitempty"`
}

// Enforcement reports every kind, and the objects of kind (or with ids).
func (e *Engine) Enforcement(kind model.Kind, ids []string) EnforcementReport {
	out := EnforcementReport{Kinds: map[model.Kind]KindEnforcement{}}
	if e.conf.store == nil {
		return out
	}
	st := e.conf.store.Current()
	var stages map[string]confapply.StageStatus
	pendingKinds, pendingIDs := map[model.Kind]bool{}, map[string]bool{}
	if e.conf.apply != nil {
		stages = e.conf.apply.Status()
		out.Stages = stages
		if p, ok := e.conf.apply.Pending(); ok {
			if rec, err := e.conf.store.RecordAt(p.Index); err == nil {
				for _, c := range rec.Changes {
					pendingKinds[c.Kind], pendingIDs[c.ID] = true, true
				}
			}
		}
	}
	out.Kinds = kindEnforcement(stages, e.conf.apply != nil, e.conf.err, pendingKinds)
	if kind == "" && len(ids) == 0 {
		return out
	}
	site, node := e.locate(st)
	out.Objects = map[string]ObjectEnforcement{}
	add := func(o model.Entity) {
		m := o.GetMeta()
		k := out.Kinds[o.Kind()]
		switch {
		case !model.AppliesTo(o, site, node):
			out.Objects[m.ID] = ObjectEnforcement{State: EnforcedNotHere, Detail: "scoped to another site or node"}
		case pendingIDs[m.ID]:
			out.Objects[m.ID] = ObjectEnforcement{State: EnforcedPending, Detail: "in the change waiting for confirmation"}
		case k.State == EnforcedPending:
			// The kind's change is pending; this object is not part of it.
			out.Objects[m.ID] = ObjectEnforcement{State: EnforcedApplied}
		default:
			out.Objects[m.ID] = ObjectEnforcement{State: k.State, Detail: k.Detail}
		}
	}
	if kind != "" {
		for _, o := range st.List(kind) {
			add(o)
		}
	}
	for _, id := range ids {
		for _, info := range model.Kinds() {
			if o, ok := st.Get(info.Kind, id); ok {
				add(o)
				break
			}
		}
	}
	return out
}

// kindEnforcement says, per registered kind, how it is enforced.
func kindEnforcement(stages map[string]confapply.StageStatus, applyOK bool, applyErr error, pending map[model.Kind]bool) map[model.Kind]KindEnforcement {
	readers := map[model.Kind][]string{}
	for name, s := range stages {
		for _, k := range s.Kinds {
			readers[k] = append(readers[k], name)
		}
	}
	out := map[model.Kind]KindEnforcement{}
	for _, info := range model.Kinds() {
		k := info.Kind
		by := append(slices.Clone(readers[k]), consumers[k]...)
		sort.Strings(by)
		ke := KindEnforcement{By: slices.Compact(by)}
		var failed []string
		for _, name := range readers[k] {
			s := stages[name]
			switch {
			case s.Failure != nil:
				failed = append(failed, fmt.Sprintf("%s: %s failed: %s", name, s.Failure.Phase, s.Failure.Error))
			case !s.Applied:
				failed = append(failed, name+": has not applied the model yet")
			}
		}
		switch {
		case len(readers[k]) > 0 && !applyOK:
			ke.State, ke.Detail = EnforcedFailed, "the apply engine is not running"
			if applyErr != nil {
				ke.Detail += ": " + applyErr.Error()
			}
		case len(failed) > 0:
			ke.State, ke.Detail = EnforcedFailed, strings.Join(failed, "; ")
		case len(readers[k]) > 0 && pending[k]:
			ke.State = EnforcedPending
		case len(ke.By) > 0:
			ke.State = EnforcedApplied
		default:
			ke.State, ke.Detail = EnforcedStoredOnly, storedOnly[k]
		}
		out[k] = ke
	}
	return out
}

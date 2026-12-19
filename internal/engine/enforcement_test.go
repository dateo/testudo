package engine

import (
	"errors"
	"testing"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/frrstage"
	"github.com/dateo/testudo/internal/fwstage"
	"github.com/dateo/testudo/internal/guacstage"
	"github.com/dateo/testudo/internal/hastage"
	"github.com/dateo/testudo/internal/ifstage"
	"github.com/dateo/testudo/internal/ipsecstage"
	"github.com/dateo/testudo/internal/ipsstage"
	"github.com/dateo/testudo/internal/lbstage"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/radstage"
	"github.com/dateo/testudo/internal/spirestage"
	"github.com/dateo/testudo/internal/svcstage"
	"github.com/dateo/testudo/internal/wgstage"
	"github.com/dateo/testudo/internal/wifistage"
	"github.com/dateo/testudo/internal/xdpstage"
)

// allStages are the stages as the engine runs them, all applied.
func allStages() map[string]confapply.StageStatus {
	out := map[string]confapply.StageStatus{}
	for name, kr := range map[string]confapply.KindReader{
		"interfaces": &ifstage.Stage{}, "wifi": &wifistage.Stage{}, "wireguard": &wgstage.Stage{}, "xdp": &xdpstage.Stage{}, "ips": &ipsstage.Stage{},
		"filter": &fwstage.Stage{}, "nac": &radstage.Stage{}, "ipsec": &ipsecstage.Stage{}, "routing": &frrstage.Stage{}, "ha": &hastage.Stage{},
		"services": &svcstage.Stage{}, "spire": &spirestage.Stage{}, "guacd": &guacstage.Stage{}, "proxy": &lbstage.Stage{},
	} {
		out[name] = confapply.StageStatus{Kinds: kr.Kinds(), Applied: true, InSync: true}
	}
	return out
}

// Every kind of the model is read by a stage or acted on by the engine;
// one that is not must say so in storedOnly, so the console never claims
// an object works when nothing uses it, or the other way round.
func TestEveryKindIsEnforcedOrStoredOnly(t *testing.T) {
	got := kindEnforcement(allStages(), true, nil, nil)
	for _, info := range model.Kinds() {
		ke, ok := got[info.Kind]
		if !ok {
			t.Errorf("%s: not reported", info.Kind)
			continue
		}
		if ke.State == EnforcedStoredOnly && storedOnly[info.Kind] == "" {
			t.Errorf("%s: nothing reads it and storedOnly does not say why", info.Kind)
		}
		if ke.State != EnforcedApplied && ke.State != EnforcedStoredOnly {
			t.Errorf("%s: %s %s", info.Kind, ke.State, ke.Detail)
		}
	}
	// The kinds the console used to call "not applied" are applied.
	for _, k := range []model.Kind{model.KindHost, model.KindHostGroup, model.KindService, model.KindServiceGroup,
		model.KindVLAN, model.KindBond, model.KindBridge, model.KindPPPoE, model.KindDHCPRelay, model.KindSNMPUser} {
		if got[k].State != EnforcedApplied {
			t.Errorf("%s: %+v", k, got[k])
		}
	}
}

func TestKindStatesFollowTheStages(t *testing.T) {
	stages := allStages()
	f := stages["filter"]
	f.Failure = &confapply.StageFailure{Phase: "apply", Error: "nft: syntax error"}
	stages["filter"] = f
	got := kindEnforcement(stages, true, nil, map[model.Kind]bool{model.KindRoute: true})
	if got[model.KindFilterRule].State != EnforcedFailed || got[model.KindFilterRule].Detail != "filter: apply failed: nft: syntax error" {
		t.Errorf("filter rule: %+v", got[model.KindFilterRule])
	}
	if got[model.KindRoute].State != EnforcedPending {
		t.Errorf("route: %+v", got[model.KindRoute])
	}
	// A kind only the engine acts on needs no apply.
	if got[model.KindCredential].State != EnforcedApplied {
		t.Errorf("credential: %+v", got[model.KindCredential])
	}
	// Without the apply engine nothing a stage renders is enforced.
	down := kindEnforcement(allStages(), false, errors.New("no nft"), nil)
	if down[model.KindZone].State != EnforcedFailed || down[model.KindUser].State != EnforcedFailed {
		t.Errorf("zone without apply: %+v; user: %+v", down[model.KindZone], down[model.KindUser])
	}
}

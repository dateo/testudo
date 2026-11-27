package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// maxmindURL is where MaxMind serves an edition to its account holders.
func maxmindURL(edition string) string {
	return "https://download.maxmind.com/geoip/databases/" + edition + "/download?suffix=tar.gz"
}

// migrateMaxMind moves the MaxMind integration of node settings into
// intelligence sources (ADR 0032, Q4): one mmdb source per edition, with a
// basic credential of the account ID and the licence key, and the setting
// switched off. The key never leaves the secret store: it is copied from
// the old credential's entry to the new one's. Settings without an
// account ID or a key say so in the log and are switched off all the same:
// their databases are uploaded to an mmdb source from now on.
func (e *Engine) migrateMaxMind(ctx context.Context) (int, error) {
	c := &e.conf
	st := c.store.Current()
	have := map[string]bool{}
	for _, o := range st.List(model.KindIntelSource) {
		have[o.(*model.IntelSource).URL] = true
	}
	var ops []confstore.Op
	made := 0
	for _, o := range st.List(model.KindNodeSettings) {
		ns := o.(*model.NodeSettings)
		if !ns.MaxMindEnabled {
			continue
		}
		var key []byte
		if ns.MaxMindCredential.ID != "" {
			if v, err := c.secrets.Get(credName(ns.MaxMindCredential.ID)); err == nil {
				key = v
			}
		}
		if len(key) == 0 && ns.MaxMindLicenseKey != "" {
			key = []byte(ns.MaxMindLicenseKey)
		}
		editions := []string{"GeoLite2-Country", "GeoLite2-ASN"}
		if strings.TrimSpace(ns.MaxMindEditions) != "" {
			editions = nil
			for _, ed := range strings.Split(ns.MaxMindEditions, ",") {
				if ed = strings.TrimSpace(ed); ed != "" {
					editions = append(editions, ed)
				}
			}
		}
		if len(key) > 0 && ns.MaxMindAccountID != "" {
			credID := uuid.NewString()
			if err := c.secrets.Put(credName(credID), key); err != nil {
				return 0, err
			}
			cred := &model.Credential{Meta: model.Meta{ID: credID, Name: "maxmind-" + ns.Name, Scope: model.ScopeGlobal,
				Description: "MaxMind account ID and licence key, moved from the node settings " + ns.Name + "."},
				Type: "basic", Username: ns.MaxMindAccountID, ValueSet: true}
			ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindCredential, ID: credID, Object: jsonOf(cred)})
			for _, ed := range editions {
				url := maxmindURL(ed)
				if have[url] {
					continue
				}
				have[url] = true
				licence := "MaxMind GeoIP2 licence"
				if strings.HasPrefix(ed, "GeoLite2") {
					licence = "GeoLite2 End User License Agreement"
				}
				src := &model.IntelSource{Meta: model.Meta{ID: uuid.NewString(), Name: strings.ToLower(ed), Scope: model.ScopeGlobal,
					Description: "Moved from the MaxMind integration of the node settings " + ns.Name + "."},
					Enabled: true, Importer: "mmdb", URL: url, Credential: model.Ref[model.Credential]{ID: credID}, License: licence}
				if ns.MaxMindRefreshHours > 0 {
					src.Refresh = fmt.Sprintf("%dh", ns.MaxMindRefreshHours)
				}
				ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindIntelSource, ID: src.ID, Object: jsonOf(src)})
				made++
			}
		} else {
			log.Printf("config: the MaxMind settings of %s have no account ID or licence key: upload its databases to an mmdb source instead", ns.Name)
		}
		off := *ns
		off.MaxMindEnabled = false
		ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindNodeSettings, ID: ns.ID, IfMatch: ns.Version, Object: jsonOf(&off)})
	}
	if len(ops) == 0 {
		return 0, nil
	}
	if _, err := c.store.Commit(ctx, "system", "the MaxMind integration becomes mmdb intelligence sources (ADR 0032, Q4)", ops); err != nil {
		return 0, err
	}
	return made, nil
}

func jsonOf(e model.Entity) json.RawMessage {
	b, _ := json.Marshal(e)
	return b
}

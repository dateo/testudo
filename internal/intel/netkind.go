package intel

import (
	"encoding/json"
	"io"
	"sort"
	"strings"
	"time"
)

// Network kind (ADR 0032, E5): access, hosting, cloud, business,
// education or unknown, per AS. Where it comes from, in order of trust:
//
//   - cloud: the AS numbers of the cloud providers whose ranges are
//     catalogue sources;
//   - hosting: a curated list of hosting AS numbers, each with its reason;
//   - PeeringDB's network type, when an operator turned the PeeringDB
//     source on (it is offered, never on by default: its Acceptable Use
//     Policy allows Internet operational use only and no passing on);
//   - a licensed database's hosting flag, per range (enrich.go);
//   - everything else is unknown. No share is ever extrapolated.

// CloudASNs are the AS numbers of cloud providers, by provider.
var CloudASNs = map[uint32]string{
	16509: "Amazon Web Services", 14618: "Amazon Web Services",
	15169: "Google", 396982: "Google Cloud", 19527: "Google",
	8075:   "Microsoft",
	31898:  "Oracle Cloud",
	45102:  "Alibaba Cloud",
	132203: "Tencent Cloud",
	36351:  "IBM Cloud",
}

// HostingASNs are hosting providers PeeringDB does not classify as such
// (it lists many as Content or NSP), each with a reference.
var HostingASNs = map[uint32]string{
	24940:  "Hetzner Online (hetzner.com)",
	16276:  "OVH (ovhcloud.com)",
	14061:  "DigitalOcean (digitalocean.com)",
	63949:  "Akamai Connected Cloud, formerly Linode (linode.com)",
	20473:  "Vultr, formerly Choopa (vultr.com)",
	51167:  "Contabo (contabo.com)",
	8560:   "IONOS (ionos.com)",
	12876:  "Scaleway (scaleway.com)",
	197540: "netcup (netcup.com)",
	60781:  "LeaseWeb Netherlands (leaseweb.com)",
	30633:  "LeaseWeb USA (leaseweb.com)",
	47583:  "Hostinger (hostinger.com)",
	9009:   "M247 (m247.com)",
	60068:  "Datacamp / CDN77 (datacamp.co.uk)",
	40676:  "Psychz Networks (psychz.net)",
	36352:  "ColoCrossing (colocrossing.com)",
}

// peeringDBKind maps PeeringDB's network types to kinds. Content networks
// are hosting and CDNs; NSPs and cable, DSL and ISPs serve subscribers.
var peeringDBKind = map[string]NetKind{
	"Cable/DSL/ISP":        KindAccess,
	"NSP":                  KindAccess,
	"Content":              KindHosting,
	"Enterprise":           KindBusiness,
	"Government":           KindBusiness,
	"Non-Profit":           KindBusiness,
	"Educational/Research": KindEducation,
}

// NetKinds is what the index knows of each AS's kind.
func (x *Index) NetKinds() map[uint32]ASInfo {
	out := map[uint32]ASInfo{}
	if x == nil {
		return out
	}
	for _, t := range x.tables {
		for asn, typ := range t.netTypes {
			if k, ok := peeringDBKind[typ]; ok {
				out[asn] = ASInfo{ASN: asn, Kind: k, KindBy: t.name + ": " + typ}
			}
		}
	}
	for asn, why := range HostingASNs {
		out[asn] = ASInfo{ASN: asn, Kind: KindHosting, KindBy: "curated hosting list: " + why}
	}
	for asn, who := range CloudASNs {
		out[asn] = ASInfo{ASN: asn, Kind: KindCloud, KindBy: "cloud provider: " + who}
	}
	return out
}

// parsePeeringDB reads PeeringDB's network list (api/net with the fields
// asn, name, info_type and info_types).
func parsePeeringDB(r io.Reader, emit func(Record) error) error {
	var doc struct {
		Data []struct {
			ASN       uint32   `json:"asn"`
			Name      string   `json:"name"`
			InfoType  string   `json:"info_type"`
			InfoTypes []string `json:"info_types"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for _, n := range doc.Data {
		typ := n.InfoType
		if typ == "" && len(n.InfoTypes) > 0 {
			types := append([]string(nil), n.InfoTypes...)
			sort.Strings(types)
			typ = types[0]
		}
		rec := Record{Type: ASNum, Value: itoa(n.ASN), Attrs: Attrs{Org: strings.TrimSpace(n.Name)}, Extra: map[string]string{"info_type": typ}}
		if err := t.add(rec, itoa(n.ASN)); err != nil {
			return err
		}
	}
	return t.done()
}

func init() {
	register(Importer{Name: "peeringdb-net", Kind: KindNetwork, Refresh: 7 * 24 * time.Hour, MinRefresh: 24 * time.Hour,
		Doc: "PeeringDB's network list (api/net): each AS with its network type, for the network kind", Parse: parsePeeringDB})
}

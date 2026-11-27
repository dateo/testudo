package model

// Action is one of an object's common next steps: shown beside Edit in the
// console's SideSheet (docs/development/design-system/components/SideSheet) and offered by
// the TUI and CLI. Href is a console address; {id}, {name} and {address}
// (the object's first address) are filled in, URL-encoded.
type Action struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Href  string `json:"href"`
}

// kindActions are the next steps per kind, the most common first; the
// SideSheet shows two.
var kindActions = map[Kind][]Action{
	KindHost: {
		{ID: "create-rule", Label: "Create rule", Icon: "shield", Href: "#/filter-rules/new?destination={id}"},
		{ID: "show-logs", Label: "Show logs", Icon: "scroll-text", Href: "#/live/logs?q={address}"},
	},
	KindHostGroup: {
		{ID: "create-rule", Label: "Create rule", Icon: "shield", Href: "#/filter-rules/new?destination={id}"},
	},
	KindZone: {
		{ID: "show-rules", Label: "Show rules", Icon: "shield", Href: "#/filter-rules?q=zone:{name}"},
	},
	KindInterface: {
		{ID: "show-logs", Label: "Show logs", Icon: "scroll-text", Href: "#/live/logs?q=iface:{name}"},
	},
	KindFilterRule: {
		{ID: "show-logs", Label: "Show logs", Icon: "scroll-text", Href: "#/live/logs?q=rule:{name}"},
		{ID: "diagnose", Label: "Diagnose", Icon: "stethoscope", Href: "#/live/diagnose"},
	},
	KindNATRule: {
		{ID: "diagnose", Label: "Diagnose", Icon: "stethoscope", Href: "#/live/diagnose"},
	},
	KindWGPeer: {
		{ID: "show-tunnel", Label: "Show the tunnel", Icon: "lock-keyhole", Href: "#/live/vpn-overview"},
	},
	KindService: {
		{ID: "create-rule", Label: "Create rule", Icon: "shield", Href: "#/filter-rules/new?services={id}"},
	},
}

// Actions returns a kind's next steps.
func Actions(k Kind) []Action { return kindActions[k] }

package intel

// Entry is a well-known source the console offers to add. Nothing in the
// catalog is fetched until a source of the model names it.
type Entry struct {
	Name     string   `json:"name"`
	Importer string   `json:"importer"`
	URL      string   `json:"url"`
	Refresh  string   `json:"refresh,omitempty"`
	Category Category `json:"category,omitempty"`
	Service  string   `json:"service,omitempty"`
	// Confidence is how sure the list is of its entries, as its makers
	// describe it.
	Confidence uint8  `json:"confidence,omitempty"`
	License    string `json:"license"`
	Homepage   string `json:"homepage"`
	// Token says in words what key the source needs, if any.
	Token string `json:"token,omitempty"`
	// Key says how to ask for that key and present it: the console makes
	// a credential of this shape together with the source.
	Key *KeyShape `json:"key,omitempty"`
	// Default puts the source in the default data (ADR 0016): reference
	// (countries, networks, services and the lists of the gravest
	// threats) or threat (the broader threat and category lists, made
	// only in mode all). Empty: offered in the catalogue only.
	Default string `json:"default,omitempty"`
	// Size is about how big a download is, for the first-run list.
	Size string `json:"size,omitempty"`

	// Curated for the catalogue (ADR 0032, E1): written for Testudo,
	// reviewed like code and never generated. Publisher is who makes the
	// data, Attribution the text its licence or terms ask to be shown next
	// to it, Description what it is, FalsePositive what to keep in mind
	// before blocking with it. Empty says nothing.
	Publisher     string `json:"publisher,omitempty"`
	Attribution   string `json:"attribution,omitempty"`
	Description   string `json:"description,omitempty"`
	FalsePositive string `json:"false_positive,omitempty"`
	// Terms, when set, are terms of use an operator confirms before the
	// source is added (never a default source).
	Terms string `json:"terms,omitempty"`
}

// curated holds the catalogue text by entry name; init puts it on the
// entries so that Catalog stays readable.
var curated = map[string][4]string{ // publisher, attribution, description, false positives
	"dbip-country-lite": {"DB-IP", "IP Geolocation by DB-IP (https://db-ip.com)",
		"The country of IPv4 and IPv6 address ranges: the free monthly edition of DB-IP's database.", ""},
	"dbip-asn-lite": {"DB-IP", "IP Geolocation by DB-IP (https://db-ip.com)",
		"The autonomous system number and organisation of address ranges: the free monthly edition of DB-IP's database.", ""},
	"iptoasn": {"iptoasn.com", "IP to ASN data from iptoasn.com",
		"Address ranges with the autonomous system that announces them, its country of registration and its description, built from BGP data.", ""},
	"geolite2-country": {"MaxMind", "This product includes GeoLite2 data created by MaxMind, available from https://www.maxmind.com",
		"The country of address ranges: MaxMind's free GeoLite2 database, for account holders.", ""},
	"geolite2-asn": {"MaxMind", "This product includes GeoLite2 data created by MaxMind, available from https://www.maxmind.com",
		"The autonomous system and organisation of address ranges: MaxMind's free GeoLite2 database, for account holders.", ""},
	"ipinfo-lite": {"IPinfo", "IP address data powered by IPinfo",
		"Country and autonomous system of address ranges: IPinfo's free Lite database, for account holders.", ""},
	"aws": {"Amazon Web Services", "IP ranges published by Amazon Web Services",
		"The address ranges of Amazon Web Services, by service and region, as Amazon publishes them for firewalls.", ""},
	"google-cloud": {"Google", "IP ranges published by Google",
		"The address ranges of Google Cloud customers' resources, by region.",
		"Anyone can rent these addresses: they say Google Cloud, not Google."},
	"google": {"Google", "IP ranges published by Google",
		"Every address range Google announces on the internet; with google-cloud it tells Google's own services from Cloud customers.", ""},
	"microsoft365": {"Microsoft", "Endpoints published by Microsoft",
		"The endpoints of Microsoft 365: addresses and names per service area, with Microsoft's category (Optimize, Allow, Default) and ports.", ""},
	"github": {"GitHub", "IP ranges published by GitHub",
		"GitHub's address ranges per function: web, API, Git, hooks, Actions, Pages and others.",
		"Actions runners are shared: an address of theirs says GitHub Actions, not whose workflow."},
	"fastly": {"Fastly", "IP ranges published by Fastly",
		"The address ranges of Fastly's content delivery network.",
		"Many sites share a CDN: an address of it says Fastly, not which site."},
	"cloudflare-v4": {"Cloudflare", "IP ranges published by Cloudflare",
		"The IPv4 ranges of Cloudflare's network.",
		"Many sites share Cloudflare: an address of it says Cloudflare, not which site."},
	"cloudflare-v6": {"Cloudflare", "IP ranges published by Cloudflare",
		"The IPv6 ranges of Cloudflare's network.",
		"Many sites share Cloudflare: an address of it says Cloudflare, not which site."},
	"peeringdb": {"PeeringDB", "Network data from PeeringDB",
		"Every network registered with PeeringDB, with its type (NSP, Content, Cable/DSL/ISP, Enterprise, Educational/Research, ...); it tells hosting from access networks.",
		"Content covers hosting and CDNs alike, and many hosting providers call themselves NSPs: a curated list corrects the best known."},
	"spamhaus-drop-v4": {"The Spamhaus Project", "Spamhaus DROP list, (c) The Spamhaus Project",
		"IPv4 netblocks hijacked or leased by professional spam or cyber-crime operations; Spamhaus advises dropping all traffic to and from them.",
		"Rare: the list holds whole netblocks under criminal control and is meant to be dropped."},
	"spamhaus-drop-v6": {"The Spamhaus Project", "Spamhaus DROP list, (c) The Spamhaus Project",
		"IPv6 netblocks hijacked or leased by professional spam or cyber-crime operations; Spamhaus advises dropping all traffic to and from them.",
		"Rare: the list holds whole netblocks under criminal control and is meant to be dropped."},
	"feodo-tracker": {"abuse.ch", "Feodo Tracker by abuse.ch",
		"Command-and-control servers of botnets such as Dridex, Emotet and QakBot, each with its malware family, port, status and when it was first seen.",
		"Low for entries online; an offline server's address may since have been cleaned or given to someone else."},
	"urlhaus-hosts": {"abuse.ch", "URLhaus by abuse.ch",
		"The hosts of URLs that distribute malware and are online, reported by the community and checked by abuse.ch.",
		"Shared hosting: a host listed for one URL can serve many harmless sites."},
	"urlhaus-urls": {"abuse.ch", "URLhaus by abuse.ch",
		"URLs that distribute malware and are online, reported by the community and checked by abuse.ch.", ""},
	"tor-exits": {"The Tor Project", "Tor exit list by the Tor Project",
		"The addresses of the Tor network's current exit relays.",
		"Not hostile in itself: Tor's users include journalists, researchers and people protecting their privacy."},
	"et-compromised": {"Proofpoint Emerging Threats", "Emerging Threats compromised IP list by Proofpoint",
		"Addresses Emerging Threats has seen compromised or attacking.",
		"Infected home connections change hands as their addresses are reassigned."},
	"firehol-level1": {"FireHOL", "FireHOL IP lists (firehol_level1)",
		"An aggregate of several lists (among them Spamhaus DROP, Feodo Tracker and dshield) meant to be safe to block by default; it also holds unroutable addresses.",
		"It includes private and reserved ranges (bogons): do not apply it to inside traffic."},
	"cins-army": {"Sentinel IPS", "CINS Army list by Sentinel IPS",
		"Addresses with a poor reputation in Sentinel IPS's CINS score, mostly scanners and attackers.",
		"Moderate: scanners include research projects, and the list changes daily."},
	"blocklist-de": {"blocklist.de", "blocklist.de",
		"Addresses that attacked the servers of blocklist.de's reporters (SSH, mail, web logins) in the last 48 hours.",
		"Moderate: dynamic addresses change hands; entries age out after 48 hours."},
	"stevenblack-hosts": {"Steven Black", "StevenBlack/hosts",
		"Names of advertising and tracking servers, a consolidated hosts file.",
		"Blocking ads breaks some sites and links in newsletters."},
}

func init() {
	for i := range Catalog {
		if c, ok := curated[Catalog[i].Name]; ok {
			Catalog[i].Publisher, Catalog[i].Attribution, Catalog[i].Description, Catalog[i].FalsePositive = c[0], c[1], c[2], c[3]
		}
	}
}

// Defaults lists the catalogue entries of the default data for a mode:
// all, reference or none.
func Defaults(mode string) []Entry {
	var out []Entry
	for _, e := range Catalog {
		if e.Default == "reference" && (mode == "all" || mode == "reference") || e.Default == "threat" && mode == "all" {
			out = append(out, e)
		}
	}
	return out
}

// KeyShape is the credential a catalogue source needs.
type KeyShape struct {
	// Type is the credential's type (bearer, basic, query, header).
	Type string `json:"type"`
	// User names what goes in the user name field of basic.
	User string `json:"user,omitempty"`
	// Value names the secret.
	Value string `json:"value"`
	// Where says where an operator gets it.
	Where string `json:"where,omitempty"`
}

// Catalog lists the sources the console offers.
var Catalog = []Entry{
	// Countries and autonomous systems.
	{Name: "dbip-country-lite", Default: "reference", Size: "8 MB", Importer: "dbip-country-csv", URL: "https://download.db-ip.com/free/dbip-country-lite-{yyyy}-{mm}.csv.gz",
		License: "CC BY 4.0 (attribution: IP Geolocation by DB-IP)", Homepage: "https://db-ip.com/db/download/ip-to-country-lite"},
	{Name: "dbip-asn-lite", Default: "reference", Size: "9 MB", Importer: "dbip-asn-csv", URL: "https://download.db-ip.com/free/dbip-asn-lite-{yyyy}-{mm}.csv.gz",
		License: "CC BY 4.0 (attribution: IP Geolocation by DB-IP)", Homepage: "https://db-ip.com/db/download/ip-to-asn-lite"},
	{Name: "iptoasn", Default: "reference", Size: "7 MB", Importer: "iptoasn", URL: "https://iptoasn.com/data/ip2asn-combined.tsv.gz",
		License: "PDDL v1.0 (public domain)", Homepage: "https://iptoasn.com/"},
	{Name: "geolite2-country", Importer: "mmdb", URL: "https://download.maxmind.com/geoip/databases/GeoLite2-Country/download?suffix=tar.gz",
		License: "GeoLite2 End User License Agreement", Homepage: "https://dev.maxmind.com/geoip/geolite2-free-geolocation-data",
		Token: "a MaxMind account ID and licence key",
		Key:   &KeyShape{Type: "basic", User: "Account ID", Value: "Licence key", Where: "https://www.maxmind.com/en/accounts/current/license-key"}},
	{Name: "geolite2-asn", Importer: "mmdb", URL: "https://download.maxmind.com/geoip/databases/GeoLite2-ASN/download?suffix=tar.gz",
		License: "GeoLite2 End User License Agreement", Homepage: "https://dev.maxmind.com/geoip/geolite2-free-geolocation-data",
		Token: "a MaxMind account ID and licence key",
		Key:   &KeyShape{Type: "basic", User: "Account ID", Value: "Licence key", Where: "https://www.maxmind.com/en/accounts/current/license-key"}},
	{Name: "ipinfo-lite", Importer: "mmdb", URL: "https://ipinfo.io/data/ipinfo_lite.mmdb?token={token}",
		License: "CC BY-SA 4.0", Homepage: "https://ipinfo.io/lite", Token: "the free access token",
		Key: &KeyShape{Type: "bearer", Value: "Access token", Where: "https://ipinfo.io/account/token"}},

	// Services: who runs a network, in the providers' own words.
	{Name: "aws", Default: "reference", Size: "2 MB", Importer: "aws", URL: "https://ip-ranges.amazonaws.com/ip-ranges.json",
		License: "published by Amazon for customers' firewalls", Homepage: "https://docs.aws.amazon.com/vpc/latest/userguide/aws-ip-ranges.html"},
	{Name: "google-cloud", Default: "reference", Size: "100 kB", Importer: "gcp", URL: "https://www.gstatic.com/ipranges/cloud.json",
		License: "published by Google for customers' firewalls", Homepage: "https://support.google.com/a/answer/10026322"},
	{Name: "google", Default: "reference", Size: "10 kB", Importer: "gcp", URL: "https://www.gstatic.com/ipranges/goog.json",
		License: "published by Google for customers' firewalls", Homepage: "https://support.google.com/a/answer/10026322"},
	{Name: "microsoft365", Default: "reference", Size: "100 kB", Importer: "m365", URL: "https://endpoints.office.com/endpoints/worldwide?clientrequestid=b10c5ed1-bad1-445f-b386-b919946339a7",
		License: "published by Microsoft for customers' firewalls", Homepage: "https://learn.microsoft.com/microsoft-365/enterprise/microsoft-365-ip-web-service"},
	{Name: "github", Default: "reference", Size: "200 kB", Importer: "github", URL: "https://api.github.com/meta",
		License: "published by GitHub for customers' firewalls", Homepage: "https://docs.github.com/rest/meta/meta"},
	{Name: "fastly", Default: "reference", Size: "5 kB", Importer: "fastly", URL: "https://api.fastly.com/public-ip-list",
		License: "published by Fastly for customers' firewalls", Homepage: "https://www.fastly.com/documentation/reference/api/utils/public-ip-list/"},
	{Name: "cloudflare-v4", Default: "reference", Size: "1 kB", Importer: "addresses", URL: "https://www.cloudflare.com/ips-v4", Service: "cloudflare", Refresh: "24h",
		License: "published by Cloudflare for customers' firewalls", Homepage: "https://www.cloudflare.com/ips/"},
	{Name: "cloudflare-v6", Default: "reference", Size: "1 kB", Importer: "addresses", URL: "https://www.cloudflare.com/ips-v6", Service: "cloudflare", Refresh: "24h",
		License: "published by Cloudflare for customers' firewalls", Homepage: "https://www.cloudflare.com/ips/"},

	// What kind of network an AS is (ADR 0032, E5): offered, never a
	// default, since its terms allow operational use only.
	{Name: "peeringdb", Size: "3 MB", Importer: "peeringdb-net", URL: "https://www.peeringdb.com/api/net?fields=asn,name,info_type,info_types",
		License: "PeeringDB Acceptable Use Policy", Homepage: "https://www.peeringdb.com/aup",
		Terms: "PeeringDB's Acceptable Use Policy allows its data to be stored only for Internet operational purposes, such as network troubleshooting and abuse handling, and forbids passing it on in bulk. This node fetches it for its own use and never passes it on. Confirm that your use is operational."},

	// Threats.
	{Name: "spamhaus-drop-v4", Default: "reference", Size: "100 kB", Importer: "spamhaus-drop", URL: "https://www.spamhaus.org/drop/drop_v4.json", Category: "attacker", Confidence: 95,
		License: "Spamhaus DROP terms (free)", Homepage: "https://www.spamhaus.org/blocklists/do-not-route-or-peer/"},
	{Name: "spamhaus-drop-v6", Default: "reference", Size: "10 kB", Importer: "spamhaus-drop", URL: "https://www.spamhaus.org/drop/drop_v6.json", Category: "attacker", Confidence: 95,
		License: "Spamhaus DROP terms (free)", Homepage: "https://www.spamhaus.org/blocklists/do-not-route-or-peer/"},
	{Name: "feodo-tracker", Default: "reference", Size: "30 kB", Importer: "feodo-json", URL: "https://feodotracker.abuse.ch/downloads/ipblocklist.json", Category: "c2", Confidence: 90,
		License: "CC0", Homepage: "https://feodotracker.abuse.ch/blocklist/"},
	// URLhaus asks for an abuse.ch Auth-Key since June 2025; its exports
	// carry the key in the path. The keyless downloads answer 410.
	{Name: "urlhaus-hosts", Importer: "urlhaus-csv-hosts", URL: "https://urlhaus-api.abuse.ch/v2/files/exports/{token}/recent.csv", Category: "malware", Confidence: 80,
		License: "CC0; abuse.ch terms of use (export volume limits)", Homepage: "https://urlhaus.abuse.ch/api/", Token: "an abuse.ch Auth-Key",
		Key: &KeyShape{Type: "bearer", Value: "Auth-Key", Where: "https://auth.abuse.ch/"}},
	{Name: "urlhaus-urls", Importer: "urlhaus-csv", URL: "https://urlhaus-api.abuse.ch/v2/files/exports/{token}/recent.csv", Category: "malware", Confidence: 80,
		License: "CC0; abuse.ch terms of use (export volume limits)", Homepage: "https://urlhaus.abuse.ch/api/", Token: "an abuse.ch Auth-Key",
		Key: &KeyShape{Type: "bearer", Value: "Auth-Key", Where: "https://auth.abuse.ch/"}},
	{Name: "tor-exits", Default: "reference", Size: "20 kB", Importer: "addresses", URL: "https://check.torproject.org/torbulkexitlist", Category: "tor", Confidence: 100,
		License: "published by the Tor Project", Homepage: "https://check.torproject.org/"},
	{Name: "et-compromised", Default: "threat", Size: "20 kB", Importer: "addresses", URL: "https://rules.emergingthreats.net/blockrules/compromised-ips.txt", Category: "attacker", Confidence: 70,
		License: "Emerging Threats open (free)", Homepage: "https://rules.emergingthreats.net/"},
	{Name: "firehol-level1", Default: "threat", Size: "100 kB", Importer: "addresses", URL: "https://raw.githubusercontent.com/firehol/blocklist-ipsets/master/firehol_level1.netset",
		Category: "attacker", Confidence: 90, License: "aggregated; see each list's terms", Homepage: "https://iplists.firehol.org/?ipset=firehol_level1"},
	{Name: "cins-army", Default: "threat", Size: "200 kB", Importer: "addresses", URL: "https://cinsscore.com/list/ci-badguys.txt", Category: "scanner", Confidence: 60,
		License: "CINS Army list (free)", Homepage: "https://cinsscore.com/"},
	{Name: "blocklist-de", Default: "threat", Size: "500 kB", Importer: "addresses", URL: "https://lists.blocklist.de/lists/all.txt", Category: "attacker", Confidence: 60,
		License: "blocklist.de (free)", Homepage: "https://www.blocklist.de/"},
	{Name: "stevenblack-hosts", Default: "threat", Size: "4 MB", Importer: "domains", URL: "https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts", Category: "ads", Confidence: 70,
		License: "MIT", Homepage: "https://github.com/StevenBlack/hosts"},
}

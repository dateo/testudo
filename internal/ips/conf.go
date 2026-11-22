package ips

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Files in the run directory.
const (
	ConfFile   = "suricata.yaml"
	RulesFile  = "testudo.rules" // the sources' rules as the policy runs them
	IntelRules = "intel.rules"   // rules over the intelligence datasets
	SocketFile = "suricata.socket"
	EveFile    = "eve.json"
)

// Config is how Suricata runs on the node.
type Config struct {
	// IPS inspects inline (NFQUEUE); otherwise a copy is taken from
	// Interfaces (AF_PACKET) and nothing is dropped.
	IPS bool
	// Queue is the first NFQUEUE number and Threads how many queues
	// (one worker each) the packet filter spreads flows over.
	Queue, Threads int
	// FailOpen lets traffic through uninspected when Suricata is down or
	// cannot keep up; without it such traffic is dropped.
	FailOpen   bool
	Interfaces []string
	HomeNet    []string
	// Categories are the threat categories whose domains Suricata looks
	// for in DNS questions, TLS server names and HTTP hosts.
	Categories []string
	// Reputation loads the address sets of application rules.
	Reputation bool
	// RunDir holds the configuration, rules, datasets and the socket;
	// LogDir the events.
	RunDir, LogDir string
}

// DatasetName is the dataset of a threat category's domains.
func DatasetName(category string) string { return "testudo-" + category }

// DatasetFile is where a category's dataset is loaded from.
func (c Config) DatasetFile(category string) string {
	return filepath.Join(c.RunDir, DatasetName(category)+".lst")
}

// The address and port groups the published rule sets use.
var portGroups = [][2]string{{"HTTP_PORTS", `"80"`}, {"SHELLCODE_PORTS", `"!80"`}, {"ORACLE_PORTS", "1521"}, {"SSH_PORTS", "22"},
	{"DNP3_PORTS", "20000"}, {"MODBUS_PORTS", "502"}, {"FILE_DATA_PORTS", `"[$HTTP_PORTS,110,143]"`}, {"FTP_PORTS", "21"},
	{"GENEVE_PORTS", "6081"}, {"VXLAN_PORTS", "4789"}, {"TEREDO_PORTS", "3544"}}

var serverGroups = []string{"HTTP_SERVERS", "SMTP_SERVERS", "SQL_SERVERS", "DNS_SERVERS", "TELNET_SERVERS", "DC_SERVERS",
	"DNP3_SERVER", "DNP3_CLIENT", "MODBUS_CLIENT", "MODBUS_SERVER", "ENIP_CLIENT", "ENIP_SERVER"}

// YAML is suricata.yaml.
func (c Config) YAML() string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	w("%%YAML 1.1")
	w("---")
	w("# Written by testudo; changes are overwritten.")
	home := c.HomeNet
	if len(home) == 0 {
		home = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}
	}
	w("vars:")
	w("  address-groups:")
	w(`    HOME_NET: "[%s]"`, strings.Join(home, ","))
	w(`    EXTERNAL_NET: "!$HOME_NET"`)
	w(`    AIM_SERVERS: "$EXTERNAL_NET"`)
	for _, g := range serverGroups {
		w(`    %s: "$HOME_NET"`, g)
	}
	w("  port-groups:")
	for _, g := range portGroups {
		w("    %s: %s", g[0], g[1])
	}
	w("default-log-dir: %s", c.LogDir)
	w("default-rule-path: %s", c.RunDir)
	w("rule-files:")
	w("  - %s", RulesFile)
	w("  - %s", IntelRules)
	w("  - %s", AppsFile)
	w("classification-file: /etc/suricata/classification.config")
	w("reference-config-file: /etc/suricata/reference.config")
	w("pid-file: %s", filepath.Join(c.RunDir, "suricata.pid"))
	if c.Reputation {
		w("reputation-categories-file: %s", filepath.Join(c.RunDir, CategoriesFile))
		w("default-reputation-path: %s", c.RunDir)
		w("reputation-files:")
		w("  - %s", ReputationFile)
	}
	cats := append([]string(nil), c.Categories...)
	sort.Strings(cats)
	if len(cats) > 0 {
		w("datasets:")
		for _, cat := range cats {
			w("  %s:", DatasetName(cat))
			w("    type: string")
			w("    load: %s", c.DatasetFile(cat))
		}
	}
	w("unix-command:")
	w("  enabled: yes")
	w("  filename: %s", filepath.Join(c.RunDir, SocketFile))
	w("outputs:")
	w("  - eve-log:")
	w("      enabled: yes")
	w("      filetype: regular")
	w("      filename: %s", EveFile)
	w("      types:")
	w("        - alert:")
	w("            tagged-packets: no")
	w("        - drop:")
	w("            alerts: yes")
	// What identifies an application: the TLS server name, the HTTP host,
	// the SSH software.
	w("        - tls")
	w("        - http")
	w("        - ssh")
	w("logging:")
	w("  default-log-level: notice")
	w("  outputs:")
	w("    - console:")
	w("        enabled: yes")
	if c.IPS {
		w("nfq:")
		w("  mode: accept")
		w("  fail-open: %s", yesNo(c.FailOpen))
	} else {
		w("af-packet:")
		for i, iface := range c.Interfaces {
			w("  - interface: %s", iface)
			w("    cluster-id: %d", 99-i)
			w("    cluster-type: cluster_flow")
			w("    defrag: yes")
		}
	}
	w("detect:")
	w("  profile: medium")
	return b.String()
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// Args are Suricata's command line for the configuration.
func (c Config) Args() []string {
	args := []string{"-c", filepath.Join(c.RunDir, ConfFile), "--pidfile", filepath.Join(c.RunDir, "suricata.pid")}
	if c.IPS {
		for q := c.Queue; q < c.Queue+max(c.Threads, 1); q++ {
			args = append(args, "-q", strconv.Itoa(q))
		}
	} else {
		args = append(args, "--af-packet")
	}
	return args
}

// The intelligence rules number from here (the local range).
const intelSIDBase = 1990000

// IntelRulesText are the rules that look for a category's domains in DNS
// questions, TLS server names and HTTP hosts: drop in prevention, alert
// in detection.
func IntelRulesText(categories []string, ips bool) string {
	cats := append([]string(nil), categories...)
	sort.Strings(cats)
	action := "alert"
	if ips {
		action = "drop"
	}
	var b strings.Builder
	b.WriteString("# Written by testudo from the intelligence records.\n")
	for i, cat := range cats {
		set := DatasetName(cat)
		sid := intelSIDBase + i*10
		fmt.Fprintf(&b, `%s dns any any -> any any (msg:"testudo intel: DNS question for a %s domain"; dns.query; dataset:isset,%s; classtype:trojan-activity; sid:%d; rev:1;)`+"\n", action, cat, set, sid+1)
		fmt.Fprintf(&b, `%s tls any any -> any any (msg:"testudo intel: TLS to a %s domain"; tls.sni; dataset:isset,%s; classtype:trojan-activity; sid:%d; rev:1;)`+"\n", action, cat, set, sid+2)
		fmt.Fprintf(&b, `%s http any any -> any any (msg:"testudo intel: HTTP to a %s domain"; http.host; dataset:isset,%s; classtype:trojan-activity; sid:%d; rev:1;)`+"\n", action, cat, set, sid+3)
	}
	return b.String()
}

// DatasetText is a dataset's file: one base64 value per line.
func DatasetText(domains []string) string {
	var b strings.Builder
	for _, d := range domains {
		b.WriteString(base64.StdEncoding.EncodeToString([]byte(d)))
		b.WriteByte('\n')
	}
	return b.String()
}

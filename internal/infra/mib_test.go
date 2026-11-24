package infra

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The standard MIB modules in mibs/ (IETF, IANA and IEEE; see
// mibs/README.md) are read here to check every OID the poller uses
// against its definition, so a wrong column or table number fails a test
// instead of a poll. Only OID assignments are read (`name … ::= { parent
// n }`); types and imports are not.

var (
	mibString  = regexp.MustCompile(`(?s)"[^"]*"`)
	mibComment = regexp.MustCompile(`--[^\n]*`)
	mibDef     = regexp.MustCompile(`(?s)\b([a-z][A-Za-z0-9-]*)\s+(?:OBJECT\s+IDENTIFIER|OBJECT-TYPE|MODULE-IDENTITY|OBJECT-IDENTITY|NOTIFICATION-TYPE|OBJECT-GROUP|NOTIFICATION-GROUP|MODULE-COMPLIANCE)\b[^:]*?(?:[^:]|:[^:]|::[^=])*?::=\s*\{([^}]*)\}`)
	mibNamed   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*\((\d+)\)$`) // 802dot3(10006)
	mibNumber  = regexp.MustCompile(`^\d+$`)
)

// mibOIDs reads every module in mibs/ and answers name -> dotted OID.
func mibOIDs(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("mibs/*.mib")
	if err != nil || len(files) == 0 {
		t.Fatalf("no MIB modules in mibs/: %v", err)
	}
	parent := map[string][]string{} // name -> value tokens
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		// Strings first (a description may hold "--"), then comments.
		src := mibComment.ReplaceAllString(mibString.ReplaceAllString(string(b), `""`), "")
		for _, m := range mibDef.FindAllStringSubmatch(src, -1) {
			parent[m[1]] = strings.Fields(m[2])
		}
	}
	out := map[string]string{"iso": "1", "ccitt": "0", "joint-iso-ccitt": "2"}
	var resolve func(name string, depth int) (string, bool)
	resolve = func(name string, depth int) (string, bool) {
		if oid, ok := out[name]; ok {
			return oid, true
		}
		toks, ok := parent[name]
		if !ok || depth > 64 || len(toks) == 0 {
			return "", false
		}
		var arcs []string
		for i, tok := range toks {
			switch m := mibNamed.FindStringSubmatch(tok); {
			case mibNumber.MatchString(tok):
				arcs = append(arcs, tok)
			case m != nil:
				arcs = append(arcs, m[1])
			case i == 0:
				base, ok := resolve(tok, depth+1)
				if !ok {
					return "", false
				}
				arcs = append(arcs, base)
			default:
				return "", false
			}
		}
		oid := strings.Join(arcs, ".")
		out[name] = oid
		return oid, true
	}
	for name := range parent {
		resolve(name, 0)
	}
	return out
}

func TestMIBReaderKnowsTheBasics(t *testing.T) {
	oids := mibOIDs(t)
	for name, want := range map[string]string{
		"mib-2": "1.3.6.1.2.1", "ifTable": "1.3.6.1.2.1.2.2", "ifHCInOctets": "1.3.6.1.2.1.31.1.1.1.6",
		"lldpRemSysName": "1.0.8802.1.1.2.1.4.1.1.9", "dot1dStpPortState": "1.3.6.1.2.1.17.2.15.1.3",
	} {
		if got := oids[name]; got != want {
			t.Errorf("%s = %q, want %s", name, got, want)
		}
	}
	if n := strconv.Itoa(len(oids)); len(oids) < 1000 {
		t.Errorf("only %s names resolved", n)
	}
}

// TestPolledTablesMatchTheirMIBs: each root Poll walks is the entry (or
// column) its MIB defines. cdpCacheTable is Cisco's own module, which is
// not shipped (mibs/README.md); its OID is checked against the number
// published in CISCO-CDP-MIB by hand.
func TestPolledTablesMatchTheirMIBs(t *testing.T) {
	oids := mibOIDs(t)
	for root, name := range map[string]string{
		oidSystem: "system", oidIfTable: "ifEntry", oidIfXTable: "ifXEntry", oidIPAddrTable: "ipAddrEntry",
		oidNetToMedia: "ipNetToMediaEntry", oidNetToPhys: "ipNetToPhysicalEntry", oidEntPhysical: "entPhysicalEntry",
		oidBasePort: "dot1dBasePortIfIndex", oidTpFdb: "dot1dTpFdbEntry", oidQTpFdb: "dot1qTpFdbEntry",
		oidQVlanCurrent: "dot1qVlanCurrentEntry", oidQVlanStatic: "dot1qVlanStaticEntry", oidQPortVlan: "dot1qPvid",
		oidLLDPLocal: "lldpLocalSystemData", oidLLDPRem: "lldpRemEntry", oidLLDPRemMan: "lldpRemManAddrEntry",
	} {
		if got := oids[name]; got != root {
			t.Errorf("%s: the poller walks %s, the MIB says %q", name, root, got)
		}
	}
	for _, tbl := range tables {
		if tbl.root == oidCDPCache {
			continue
		}
		found := false
		for _, oid := range oids {
			if oid == tbl.root {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("table %s (%s) is defined in no shipped MIB", tbl.name, tbl.root)
		}
	}
}

// TestRecordedRootsAreStandard: every standard subtree a recording walks
// is defined in a shipped MIB.
func TestRecordedRootsAreStandard(t *testing.T) {
	oids := mibOIDs(t)
	defined := map[string]bool{}
	for _, oid := range oids {
		defined[oid] = true
	}
	for _, r := range recordRoots {
		if !defined[r.root] {
			t.Errorf("%s (%s) is defined in no shipped MIB", r.name, r.root)
		}
	}
}

// TestParsedColumnsMatchTheirMIBs: the columns the N4 parsers read.
func TestParsedColumnsMatchTheirMIBs(t *testing.T) {
	oids := mibOIDs(t)
	for oid, name := range map[string]string{
		oidIfTable + ".10": "ifInOctets", oidIfTable + ".13": "ifInDiscards", oidIfTable + ".14": "ifInErrors",
		oidIfTable + ".16": "ifOutOctets", oidIfTable + ".19": "ifOutDiscards", oidIfTable + ".20": "ifOutErrors",
		oidIfXTable + ".6": "ifHCInOctets", oidIfXTable + ".10": "ifHCOutOctets",
		oidIfXTable + ".7": "ifHCInUcastPkts", oidIfXTable + ".8": "ifHCInMulticastPkts", oidIfXTable + ".9": "ifHCInBroadcastPkts",
		oidIfXTable + ".11": "ifHCOutUcastPkts", oidIfXTable + ".12": "ifHCOutMulticastPkts", oidIfXTable + ".13": "ifHCOutBroadcastPkts",
		oidDot3Stats + ".3": "dot3StatsFCSErrors", oidDot3Stats + ".19": "dot3StatsDuplexStatus",
		oidStp + ".2": "dot1dStpPriority", oidStp + ".5": "dot1dStpDesignatedRoot", oidStp + ".6": "dot1dStpRootCost", oidStp + ".7": "dot1dStpRootPort",
		oidStpPort + ".3": "dot1dStpPortState", oidStpExt + ".3": "dot1dStpPortOperEdgePort",
		oidPethMain + ".2": "pethMainPsePower", oidPethMain + ".3": "pethMainPseOperStatus", oidPethMain + ".4": "pethMainPseConsumptionPower",
		oidPethMain + ".5": "pethMainPseUsageThreshold", oidPethPort + ".3": "pethPsePortAdminEnable", oidPethPort + ".6": "pethPsePortDetectionStatus",
		oidPethPort + ".10": "pethPsePortPowerClassifications", oidLagPort + ".13": "dot3adAggPortAttachedAggID", oidIfStack + ".3": "ifStackStatus",
		oidEntAlias + ".2": "entAliasMappingIdentifier", oidEntPhysical + ".4": "entPhysicalContainedIn", oidEntPhysical + ".5": "entPhysicalClass",
		oidEntPhysical + ".6": "entPhysicalParentRelPos", oidEntPhysical + ".7": "entPhysicalName", oidEntPhysical + ".11": "entPhysicalSerialNum",
		oidEntPhysical + ".13": "entPhysicalModelName",
	} {
		if got := oids[name]; got != oid {
			t.Errorf("%s: the parser reads %s, the MIB says %q", name, oid, got)
		}
	}
}

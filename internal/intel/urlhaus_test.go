package intel

import (
	"strings"
	"testing"
)

const urlhausCSV = `################################################################
# abuse.ch URLhaus Database Dump (CSV - recent URLs only)       #
################################################################
#
# id,dateadded,url,url_status,last_online,threat,tags,urlhaus_link,reporter
"3061234","2025-07-01 10:00:00","http://198.51.100.7/bins/x.sh","online","2025-07-01 10:00:00","malware_download","elf,mirai","https://urlhaus.abuse.ch/url/3061234/","r1"
"3061235","2025-07-01 10:01:00","https://bad.example/payload.exe","online","2025-07-01 10:01:00","malware_download","None","https://urlhaus.abuse.ch/url/3061235/","r2"
"3061236","2025-07-01 10:02:00","https://bad.example/other.exe","online","2025-07-01 10:02:00","malware_download","exe","https://urlhaus.abuse.ch/url/3061236/","r2"
"3061237","2025-07-01 10:03:00","https://gone.example/x","offline","","malware_download","","https://urlhaus.abuse.ch/url/3061237/","r3"
`

func parseWith(t *testing.T, name string) []Record {
	t.Helper()
	imp, ok := ImporterNamed(name)
	if !ok {
		t.Fatalf("no importer %s", name)
	}
	var got []Record
	if err := imp.Parse(strings.NewReader(urlhausCSV), func(r Record) error { got = append(got, r); return nil }); err != nil {
		t.Fatal(err)
	}
	return got
}

// The URLs online, with their tags; the offline one is left out.
func TestURLhausURLs(t *testing.T) {
	got := parseWith(t, "urlhaus-csv")
	if len(got) != 3 || got[0].Type != URL || len(got[0].Tags) != 2 || got[1].Tags != nil {
		t.Fatalf("%+v", got)
	}
}

// Their hosts, once each: an address as a network, a name as a domain.
func TestURLhausHosts(t *testing.T) {
	got := parseWith(t, "urlhaus-csv-hosts")
	if len(got) != 2 || got[0].Type != Network || got[0].Value != "198.51.100.7/32" || got[1].Type != Domain || got[1].Value != "bad.example" {
		t.Fatalf("%+v", got)
	}
}

// The page abuse.ch answers instead of a file is not a list.
func TestURLhausRejectsAPage(t *testing.T) {
	imp, _ := ImporterNamed("urlhaus-csv")
	page := strings.Repeat("<html><body>Unauthorized</body></html>\n", 30)
	if err := imp.Parse(strings.NewReader(page), func(Record) error { return nil }); err == nil {
		t.Fatal("a page passed as a list")
	}
}

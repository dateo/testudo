// Command ianagen reads the IANA Service Name and Transport Protocol Port
// Number Registry (CSV) and writes the compact table the services package
// embeds: one line per TCP or UDP assignment with a name, as
// "proto<TAB>from<TAB>to<TAB>name<TAB>description", gzipped, with a
// header naming the source, the time it was read and its terms.
//
//	go run ./internal/services/ianagen [-in file.csv] -out internal/services/iana.tsv.gz
package main

import (
	"compress/gzip"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const source = "https://www.iana.org/assignments/service-names-port-numbers/service-names-port-numbers.csv"

func main() {
	in := flag.String("in", "", "read this CSV instead of asking IANA")
	out := flag.String("out", "iana.tsv.gz", "where to write the table")
	flag.Parse()
	var r io.Reader
	if *in != "" {
		f, err := os.Open(*in)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		r = f
	} else {
		req, _ := http.NewRequest(http.MethodGet, source, nil)
		req.Header.Set("User-Agent", "testudo-ianagen")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			log.Fatalf("%s: %s", source, res.Status)
		}
		r = res.Body
	}
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	head, err := cr.Read()
	if err != nil {
		log.Fatal(err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"Service Name", "Port Number", "Transport Protocol", "Description"} {
		if _, ok := col[need]; !ok {
			log.Fatalf("the registry has no column %q", need)
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	zw := gzip.NewWriter(f)
	fmt.Fprintf(zw, "# IANA Service Name and Transport Protocol Port Number Registry\n# %s, read %s\n# Terms: IANA/IETF licensing of protocol registries (2021)\n",
		source, time.Now().UTC().Format("2006-01-02"))
	n := 0
	seen := map[string]bool{}
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		get := func(k string) string { return strings.TrimSpace(row[col[k]]) }
		name, port, proto := get("Service Name"), get("Port Number"), strings.ToLower(get("Transport Protocol"))
		if name == "" || port == "" || (proto != "tcp" && proto != "udp") {
			continue
		}
		from, to, _ := strings.Cut(port, "-")
		if to == "" {
			to = from
		}
		a, err1 := strconv.Atoi(from)
		b, err2 := strconv.Atoi(to)
		if err1 != nil || err2 != nil || a < 0 || b > 65535 || b < a {
			continue
		}
		key := fmt.Sprint(proto, a, b)
		if seen[key] {
			continue // the first name of an assignment is the primary one
		}
		seen[key] = true
		desc := strings.Join(strings.Fields(get("Description")), " ")
		fmt.Fprintf(zw, "%s\t%d\t%d\t%s\t%s\n", proto, a, b, name, desc)
		n++
	}
	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d assignments written to %s", n, *out)
}

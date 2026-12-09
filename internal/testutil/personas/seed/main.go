// Command seed loads the QA personas into a running console through its
// API, for walking the UI as each of them (docs/development/testing/persona-qa.md):
//
//	go run ./internal/testutil/personas/seed -url http://host:3000 -password <first-run password> -out dist/qa/personas.json
//
// It makes the fixture world's sites, the personas' own roles and one
// local user with a random password per persona that has an account,
// and writes the logins to -out (mode 0600; dist/ is not committed).
// Every account is local so a browser can sign in with a password; the Go
// fixture (personas.Load) keeps each persona's real identity source.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"

	"github.com/dateo/testudo/internal/testutil/personas"
)

type client struct {
	base string
	hc   *http.Client
}

func (c *client) call(method, path string, body any) (int, map[string]any, error) {
	var rd io.Reader
	if body != nil {
		js, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(js)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.base)
	res, err := c.hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	if len(raw) > 0 && json.Unmarshal(raw, &out) != nil {
		out = map[string]any{"raw": string(raw)}
	}
	return res.StatusCode, out, nil
}

// create posts an object and confirms the change if one waits.
func (c *client) create(path string, body any) string {
	status, out, err := c.call("POST", path, body)
	if err != nil || status != 201 {
		log.Fatalf("POST %s: %d %v %v", path, status, out, err)
	}
	if _, st, _ := c.call("GET", "/api/v1/apply", nil); st["pending"] != nil {
		if status, out, err := c.call("POST", "/api/v1/apply/confirm", nil); err != nil || status != 204 {
			log.Fatalf("confirm after %s: %d %v %v", path, status, out, err)
		}
	}
	id, _ := out["id"].(string)
	return id
}

// existing maps the names of a collection's objects to their IDs.
func (c *client) existing(path string) map[string]string {
	req, _ := http.NewRequest("GET", c.base+path, nil)
	res, err := c.hc.Do(req)
	if err != nil {
		log.Fatalf("GET %s: %v", path, err)
	}
	defer res.Body.Close()
	var items []struct{ ID, Name string }
	if err := json.NewDecoder(res.Body).Decode(&items); err != nil || res.StatusCode != 200 {
		log.Fatalf("GET %s: %d %v", path, res.StatusCode, err)
	}
	ids := map[string]string{}
	for _, it := range items {
		ids[it.Name] = it.ID
	}
	return ids
}

func password() string {
	b := make([]byte, 15)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Login is one persona's account as the walk uses it.
type Login struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	JobTitle string   `json:"job_title"`
	Username string   `json:"username"`
	Password string   `json:"password,omitempty"`
	Roles    []string `json:"roles"`
	Disabled bool     `json:"disabled,omitempty"`
}

func main() {
	base := flag.String("url", "", "the console, as the browser reaches it (http://<hostname>:<port>)")
	admin := flag.String("password", "", "the first-run password of the user testudo")
	outPath := flag.String("out", "dist/qa/personas.json", "where the logins go (0600)")
	flag.Parse()
	if *base == "" || *admin == "" {
		flag.Usage()
		os.Exit(2)
	}
	jar, _ := cookiejar.New(nil)
	c := &client{base: *base, hc: &http.Client{Jar: jar}}
	form := url.Values{"username": {"testudo"}, "password": {*admin}}
	req, _ := http.NewRequest("POST", c.base+"/login", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", c.base)
	res, err := c.hc.Do(req)
	if err != nil {
		log.Fatalf("login: %v", err)
	}
	res.Body.Close()
	if status, _, _ := c.call("GET", "/api/v1/whoami", nil); status != 200 {
		log.Fatalf("login as testudo failed: whoami %d", status)
	}

	sites := c.existing("/api/v1/sites")
	for _, name := range []string{personas.SiteBerlin, personas.SiteHamburg, personas.SiteAcme} {
		if sites[name] == "" {
			sites[name] = c.create("/api/v1/sites", map[string]any{"name": name, "scope": "global"})
		}
	}
	roles := c.existing("/api/v1/roles")
	for _, r := range personas.OwnRoles(sites) {
		if roles[r.Name] == "" {
			// No second factor for the walk: the browser cannot read an
			// authenticator. Ada's tasks cover enrolling one.
			roles[r.Name] = c.create("/api/v1/roles", map[string]any{"name": r.Name, "scope": "global",
				"description": r.Description, "permissions": r.Permissions})
		}
	}
	users := c.existing("/api/v1/users")
	var logins []Login
	for _, p := range personas.All {
		if p.Source == "" {
			continue
		}
		var refs []string
		for _, r := range p.Roles {
			if roles[r] == "" {
				log.Fatalf("%s: the console has no role %q", p.ID, r)
			}
			refs = append(refs, roles[r])
		}
		id := users[p.Username()]
		if id == "" {
			id = c.create("/api/v1/users", map[string]any{"name": p.Username(), "scope": "global", "username": p.Username(),
				"email": p.Username() + "@example.com", "source": "local", "roles": refs, "disabled": p.Disabled,
				"description": "QA persona " + p.ID + ": " + p.JobTitle})
		}
		l := Login{ID: p.ID, Name: p.Name, JobTitle: p.JobTitle, Username: p.Username(), Roles: p.Roles, Disabled: p.Disabled}
		if !p.Disabled {
			l.Password = password()
			if status, out, err := c.call("POST", "/api/v1/users/"+id+"/password", map[string]any{"password": l.Password}); err != nil || status != 204 {
				log.Fatalf("%s: password: %d %v %v", p.ID, status, out, err)
			}
		}
		logins = append(logins, l)
	}
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o700); err != nil {
		log.Fatal(err)
	}
	js, _ := json.MarshalIndent(map[string]any{"url": *base, "personas": logins}, "", "  ")
	if err := os.WriteFile(*outPath, js, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("seed: %d personas with accounts, logins in %s\n", len(logins), *outPath)
}

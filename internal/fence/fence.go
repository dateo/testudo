// Package fence powers off (or resets) a node through its management
// controller or its power: STONITH, "shoot the other node in the head",
// so that a node that takes over an HA pair's addresses knows the partner
// it lost contact with is really down and cannot hold them too.
//
// Redfish, the HTTP/JSON standard of server controllers (iDRAC, iLO, XCC,
// most others), is built in. Everything else (IPMI, switched power strips,
// hypervisors) goes through the open-source fence agents, run as separate
// programs with their options on standard input.
package fence

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Device is what fences one node.
type Device struct {
	// Type is "redfish" or "agent".
	Type string
	// Address is the controller's base URL for Redfish (https://bmc1); for
	// an agent it is passed as its ip option when set.
	Address  string
	Username string
	Password string
	// System is the Redfish system's path (/redfish/v1/Systems/1); empty
	// takes the controller's only (first) system.
	System string
	// CA holds the certificates the controller's certificate is checked
	// against (PEM); empty is the system's. Insecure skips the check.
	CA       string
	Insecure bool
	// Agent is the fence agent's program name (fence_ipmilan,
	// fence_apc_snmp...); Options are its key=value options.
	Agent   string
	Options []string
	// Action is "off" (the default) or "reboot".
	Action string
	// Wait is how long a power-off has to be confirmed; 0 is a minute.
	Wait time.Duration
}

// AgentDirs are where fence agents are looked for.
var AgentDirs = []string{"/usr/sbin", "/usr/bin", "/sbin"}

var (
	agentRe  = regexp.MustCompile(`^fence_[a-z0-9_]{1,48}$`)
	optKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,47}$`)
)

// Check refuses a device that cannot work, before it is needed.
func (d Device) Check() error {
	switch d.Type {
	case "redfish":
		u, err := url.Parse(d.Address)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return fmt.Errorf("fence: %q is not the controller's address", d.Address)
		}
		if d.System != "" && !strings.HasPrefix(d.System, "/redfish/v1/") {
			return fmt.Errorf("fence: %q is not a Redfish system path", d.System)
		}
	case "agent":
		if !agentRe.MatchString(d.Agent) {
			return fmt.Errorf("fence: %q is not a fence agent's name", d.Agent)
		}
		for _, o := range d.Options {
			k, v, ok := strings.Cut(o, "=")
			if !ok || !optKeyRe.MatchString(k) || strings.ContainsAny(v, "\n\r") {
				return fmt.Errorf("fence: option %q is not key=value", o)
			}
			if k == "action" || k == "password" {
				return fmt.Errorf("fence: option %s is set by Testudo", k)
			}
		}
	default:
		return fmt.Errorf("fence: type %q", d.Type)
	}
	switch d.Action {
	case "", "off", "reboot":
	default:
		return fmt.Errorf("fence: action %q", d.Action)
	}
	return nil
}

func (d Device) action() string {
	if d.Action == "" {
		return "off"
	}
	return d.Action
}

func (d Device) wait() time.Duration {
	if d.Wait == 0 {
		return time.Minute
	}
	return d.Wait
}

// Fence powers the node off (and confirms it is off) or resets it.
func (d Device) Fence(ctx context.Context) error {
	if err := d.Check(); err != nil {
		return err
	}
	if d.Type == "agent" {
		_, err := d.runAgent(ctx, d.action())
		return err
	}
	c, sys, err := d.redfish(ctx)
	if err != nil {
		return err
	}
	reset := "ForceOff"
	if d.action() == "reboot" {
		reset = "ForceRestart"
	}
	if err := c.post(ctx, sys+"/Actions/ComputerSystem.Reset", map[string]string{"ResetType": reset}); err != nil {
		return err
	}
	if reset != "ForceOff" {
		return nil
	}
	deadline := time.Now().Add(d.wait())
	for {
		state, err := c.power(ctx, sys)
		if err == nil && state == "Off" {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("fence: the node is not off after %s (%s %v)", d.wait(), state, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// Status reports the node's power state ("On", "Off"...), which also
// proves the address and the credentials.
func (d Device) Status(ctx context.Context) (string, error) {
	if err := d.Check(); err != nil {
		return "", err
	}
	if d.Type == "agent" {
		// The agents answer status with 0 for on and 2 for off.
		_, err := d.runAgent(ctx, "status")
		var ee *exec.ExitError
		switch {
		case err == nil:
			return "On", nil
		case errors.As(err, &ee) && ee.ExitCode() == 2:
			return "Off", nil
		}
		return "", err
	}
	c, sys, err := d.redfish(ctx)
	if err != nil {
		return "", err
	}
	return c.power(ctx, sys)
}

// ---- Redfish ----------------------------------------------------------

type redfishClient struct {
	base, user, pass string
	hc               *http.Client
}

func (d Device) redfish(ctx context.Context) (*redfishClient, string, error) {
	tc := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: d.Insecure}
	if d.CA != "" {
		tc.RootCAs = x509.NewCertPool()
		if !tc.RootCAs.AppendCertsFromPEM([]byte(d.CA)) {
			return nil, "", errors.New("fence: the controller's authority holds no certificate")
		}
	}
	c := &redfishClient{base: strings.TrimRight(d.Address, "/"), user: d.Username, pass: d.Password,
		hc: &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{TLSClientConfig: tc}}}
	if d.System != "" {
		return c, d.System, nil
	}
	var systems struct {
		Members []struct {
			ID string `json:"@odata.id"`
		} `json:"Members"`
	}
	if err := c.get(ctx, "/redfish/v1/Systems", &systems); err != nil {
		return nil, "", err
	}
	if len(systems.Members) == 0 {
		return nil, "", errors.New("fence: the controller lists no system")
	}
	return c, systems.Members[0].ID, nil
}

func (c *redfishClient) do(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.user, c.pass)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("fence: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("fence: %s %s: %s %s", method, path, res.Status, strings.TrimSpace(string(raw[:min(len(raw), 200)])))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (c *redfishClient) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *redfishClient) post(ctx context.Context, path string, body any) error {
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *redfishClient) power(ctx context.Context, sys string) (string, error) {
	var s struct {
		PowerState string `json:"PowerState"`
	}
	if err := c.get(ctx, sys, &s); err != nil {
		return "", err
	}
	return s.PowerState, nil
}

// ---- fence agents ------------------------------------------------------

// runAgent runs the agent with its options on standard input, as the
// fence agents take them (the password never on the command line).
func (d Device) runAgent(ctx context.Context, action string) (string, error) {
	bin := ""
	for _, dir := range AgentDirs {
		p := filepath.Join(dir, d.Agent)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			bin = p
			break
		}
	}
	if bin == "" {
		return "", fmt.Errorf("fence: the agent %s is not installed (fence-agents)", d.Agent)
	}
	var in strings.Builder
	if d.Address != "" {
		fmt.Fprintf(&in, "ip=%s\n", d.Address)
	}
	if d.Username != "" {
		fmt.Fprintf(&in, "username=%s\n", d.Username)
	}
	if d.Password != "" {
		fmt.Fprintf(&in, "password=%s\n", d.Password)
	}
	for _, o := range d.Options {
		in.WriteString(o + "\n")
	}
	fmt.Fprintf(&in, "action=%s\n", action)
	cctx, cancel := context.WithTimeout(ctx, d.wait()+time.Minute)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin)
	cmd.Stdin = strings.NewReader(in.String())
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	text := strings.TrimSpace(out.String())
	if err != nil {
		if len(text) > 300 {
			text = text[len(text)-300:]
		}
		return text, fmt.Errorf("fence: %s %s: %w: %s", d.Agent, action, err, text)
	}
	return text, nil
}

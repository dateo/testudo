package netops

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/strongswan/govici/vici"
)

func viciSession(socket string) (*vici.Session, error) {
	s, err := vici.NewSession(vici.WithSocketPath(socket))
	if err != nil {
		return nil, fmt.Errorf("ipsec: charon's control socket %s: %w", socket, err)
	}
	return s, nil
}

func viciCall(s *vici.Session, cmd string, in *vici.Message) (*vici.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := s.Call(ctx, cmd, in)
	if err != nil {
		return nil, fmt.Errorf("ipsec: %s: %w", cmd, err)
	}
	if err := out.Err(); err != nil {
		return nil, fmt.Errorf("ipsec: %s: %w", cmd, err)
	}
	return out, nil
}

func msg(kv ...any) *vici.Message {
	m := vici.NewMessage()
	for i := 0; i+1 < len(kv); i += 2 {
		switch v := kv[i+1].(type) {
		case string:
			if v == "" {
				continue
			}
		case []string:
			if len(v) == 0 {
				continue
			}
		}
		_ = m.Set(kv[i].(string), kv[i+1])
	}
	return m
}

// connMessage is the load-conn request for c.
func connMessage(c IPsecConn) *vici.Message {
	ifid := ""
	if c.IfID > 0 {
		ifid = strconv.FormatUint(uint64(c.IfID), 10)
	}
	start := c.StartAction
	if start == "" {
		start = "start"
	}
	child := msg("local_ts", c.LocalTS, "remote_ts", c.RemoteTS, "esp_proposals", c.ESPProposals,
		"start_action", start, "dpd_action", "restart", "close_action", "start", "if_id_in", ifid, "if_id_out", ifid)
	conn := msg("version", "2", "local_addrs", c.LocalAddrs, "remote_addrs", c.RemoteAddrs, "proposals", c.Proposals,
		"dpd_delay", c.DPDDelay, "if_id_in", ifid, "if_id_out", ifid,
		"local-1", msg("auth", "psk", "id", c.LocalID),
		"remote-1", msg("auth", "psk", "id", c.RemoteID),
		"children", msg("net", child))
	return msg(IPsecPrefix+c.Name, conn)
}

// sharedOwner is the identity a pre-shared key belongs to: the peer's id,
// or its address. A responder for any peer has a key for anyone.
func sharedOwner(c IPsecConn) []string {
	if c.RemoteID != "" {
		return []string{c.RemoteID}
	}
	for _, a := range c.RemoteAddrs {
		if a != "%any" {
			return []string{a}
		}
	}
	return nil
}

func listOf(m *vici.Message, key string) []string {
	switch v := m.Get(key).(type) {
	case []string:
		return v
	case string:
		return []string{v}
	}
	return nil
}

func (w *Writer) syncIPsecDirect(spec IPsecSpec) error {
	if err := spec.Validate(); err != nil {
		return err
	}
	s, err := viciSession(spec.Socket)
	if err != nil {
		return err
	}
	defer s.Close()
	var errs []error
	want := map[string]bool{}
	for _, c := range spec.Conns {
		want[IPsecPrefix+c.Name] = true
		key := msg("id", IPsecPrefix+c.Name, "type", "IKE", "data", c.PSK, "owners", sharedOwner(c))
		if _, err := viciCall(s, "load-shared", key); err != nil {
			errs = append(errs, err)
			continue
		}
		if _, err := viciCall(s, "load-conn", connMessage(c)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c.Name, err))
		}
	}
	// What Testudo loaded before and no longer wants.
	if conns, err := viciCall(s, "get-conns", nil); err == nil {
		for _, name := range listOf(conns, "conns") {
			if strings.HasPrefix(name, IPsecPrefix) && !want[name] {
				if _, err := viciCall(s, "unload-conn", msg("name", name)); err != nil {
					errs = append(errs, err)
				}
				// Its SAs go too, so the tunnel is down, not just forgotten.
				_, _ = viciCall(s, "terminate", msg("ike", name, "force", "yes", "timeout", "-1"))
			}
		}
	} else {
		errs = append(errs, err)
	}
	if keys, err := viciCall(s, "get-shared", nil); err == nil {
		for _, id := range listOf(keys, "keys") {
			if strings.HasPrefix(id, IPsecPrefix) && !want[id] {
				if _, err := viciCall(s, "unload-shared", msg("id", id)); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	return errors.Join(errs...)
}

func (w *Writer) ipsecStatusDirect(socket string) ([]IPsecSA, error) {
	s, err := viciSession(socket)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	sas := map[string]IPsecSA{}
	conns, err := viciCall(s, "get-conns", nil)
	if err != nil {
		return nil, err
	}
	for _, name := range listOf(conns, "conns") {
		if strings.HasPrefix(name, IPsecPrefix) {
			sas[name] = IPsecSA{Name: strings.TrimPrefix(name, IPsecPrefix)}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for ev, err := range s.CallStreaming(ctx, "list-sas", "list-sa", nil) {
		if err != nil {
			return nil, fmt.Errorf("ipsec: list-sas: %w", err)
		}
		for _, name := range ev.Keys() {
			sa, ok := sas[name]
			ike, _ := ev.Get(name).(*vici.Message)
			if !ok || ike == nil {
				continue
			}
			state, _ := ike.Get("state").(string)
			if sa.State == "ESTABLISHED" && state != "ESTABLISHED" {
				continue // keep the better of two SAs during a rekey
			}
			sa.State = state
			sa.Remote, _ = ike.Get("remote-host").(string)
			sa.Established, _ = ike.Get("established").(string)
			sa.ChildUp, sa.BytesIn, sa.BytesOut = false, 0, 0
			if children, ok := ike.Get("child-sas").(*vici.Message); ok {
				for _, k := range children.Keys() {
					child, _ := children.Get(k).(*vici.Message)
					if child == nil {
						continue
					}
					if st, _ := child.Get("state").(string); st == "INSTALLED" {
						sa.ChildUp = true
					}
					in, _ := strconv.ParseUint(fmt.Sprint(child.Get("bytes-in")), 10, 64)
					out, _ := strconv.ParseUint(fmt.Sprint(child.Get("bytes-out")), 10, 64)
					sa.BytesIn += in
					sa.BytesOut += out
				}
			}
			sas[name] = sa
		}
	}
	out := make([]IPsecSA, 0, len(sas))
	for _, sa := range sas {
		out = append(out, sa)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

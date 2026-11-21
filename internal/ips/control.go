package ips

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Control talks to Suricata's command socket (unix-command): JSON
// messages, each answer ending in a newline.
type Control struct {
	Socket string
}

type reply struct {
	Return  string          `json:"return"`
	Message json.RawMessage `json:"message"`
}

// Do runs commands on one connection, in order, and stops at the first
// that fails.
func (c Control) Do(ctx context.Context, cmds ...Command) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", c.Socket)
	if err != nil {
		return fmt.Errorf("ips: control socket: %w", err)
	}
	defer conn.Close()
	deadline := time.Now().Add(10 * time.Minute) // a rule reload takes a while
	if dl, ok := ctx.Deadline(); ok {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)
	rd := bufio.NewReaderSize(conn, 64<<10)
	exchange := func(msg any) (reply, error) {
		raw, _ := json.Marshal(msg)
		if _, err := conn.Write(append(raw, '\n')); err != nil {
			return reply{}, err
		}
		line, err := rd.ReadBytes('\n')
		if err != nil {
			return reply{}, err
		}
		var r reply
		if err := json.Unmarshal(line, &r); err != nil {
			return reply{}, fmt.Errorf("ips: control socket answered %q", line)
		}
		return r, nil
	}
	if r, err := exchange(map[string]string{"version": "0.2"}); err != nil || r.Return != "OK" {
		return fmt.Errorf("ips: control socket: %v %s", err, r.Message)
	}
	for _, cmd := range cmds {
		r, err := exchange(cmd)
		if err != nil {
			return fmt.Errorf("ips: %s: %w", cmd.Command, err)
		}
		if r.Return != "OK" && !cmd.mayFail {
			return fmt.Errorf("ips: %s: %s", cmd.Command, r.Message)
		}
	}
	return nil
}

// Command is one message for the socket.
type Command struct {
	Command   string         `json:"command"`
	Arguments map[string]any `json:"arguments,omitempty"`
	mayFail   bool
}

// ReloadRules has Suricata load its rule files again.
func ReloadRules() Command { return Command{Command: "reload-rules"} }

// DatasetAdd and DatasetRemove change one entry of a string dataset.
func DatasetAdd(set, value string) Command {
	return Command{Command: "dataset-add", Arguments: map[string]any{"setname": set, "settype": "string",
		"datavalue": base64.StdEncoding.EncodeToString([]byte(value))}}
}

func DatasetRemove(set, value string) Command {
	return Command{Command: "dataset-remove", mayFail: true, Arguments: map[string]any{"setname": set, "settype": "string",
		"datavalue": base64.StdEncoding.EncodeToString([]byte(value))}}
}

package guacproto

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEncodeCountsCodePoints(t *testing.T) {
	got := string(Encode("clipboard", "Grüße", ""))
	if got != "9.clipboard,5.Grüße,0.;" {
		t.Fatalf("%q", got)
	}
}

func TestReadRoundTrip(t *testing.T) {
	in := "4.size,4.1024,3.768;3.nop;0.,4.ping,13.1700000000000;5.mouse,2.10,2.20,1.1;3.key,4.Grüß,1.1;"
	r := NewReader(strings.NewReader(in))
	var out strings.Builder
	var ops []string
	for {
		ins, raw, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != ins.String() {
			t.Fatalf("raw %q, encoded %q", raw, ins.String())
		}
		out.Write(raw)
		ops = append(ops, ins.Opcode)
	}
	if out.String() != in || strings.Join(ops, " ") != "size nop  mouse key" {
		t.Fatalf("%q %q", out.String(), ops)
	}
}

func TestReadRefusesGarbage(t *testing.T) {
	for _, in := range []string{"x.size;", "4.size", "4.size,", "4.sizeX", ".;", "999999.a;", "4.si"} {
		_, _, err := NewReader(strings.NewReader(in)).Read()
		if err == nil || err == io.EOF {
			t.Errorf("%q: %v", in, err)
		}
	}
	big := "8193." + strings.Repeat("a", 8193) + ";"
	if _, _, err := NewReader(strings.NewReader(big)).Read(); !errors.Is(err, ErrMalformed) {
		t.Errorf("oversized: %v", err)
	}
}

func TestParseKeepsTheRest(t *testing.T) {
	ins, rest, err := Parse([]byte("3.nop;0.,4.ping,2.42;5.mou"))
	if err != nil || len(ins) != 2 || ins[1].Opcode != "" || ins[1].Args[1] != "42" || string(rest) != "5.mou" {
		t.Fatalf("%v %q %v", ins, rest, err)
	}
	ins, rest, err = Parse(append(rest, []byte("se,1.1,1.2,1.0;3.key,3.Gr\xc3")...))
	if err != nil || len(ins) != 1 || ins[0].Opcode != "mouse" || string(rest) != "3.key,3.Gr\xc3" {
		t.Fatalf("%v %q %v", ins, rest, err)
	}
}

// TestHandshakeAgainstGuacd replays guacd 1.6.0's side of an SSH
// handshake (testdata) and checks what the console's side sends.
func TestHandshakeAgainstGuacd(t *testing.T) {
	f, err := os.ReadFile("testdata/ssh-handshake.txt")
	if err != nil {
		t.Fatal(err)
	}
	var server []string
	for _, l := range strings.Split(string(f), "\n") {
		if s, ok := strings.CutPrefix(l, "S: "); ok {
			server = append(server, s)
		}
	}
	client, guacd := net.Pipe()
	defer client.Close()
	got := make(chan []Instruction, 1)
	go func() {
		defer guacd.Close()
		r := NewReader(guacd)
		var seen []Instruction
		in, _, _ := r.Read()
		seen = append(seen, in)
		io.WriteString(guacd, server[0])
		for {
			in, _, err := r.Read()
			if err != nil {
				break
			}
			seen = append(seen, in)
			if in.Opcode == "connect" {
				io.WriteString(guacd, server[1])
				break
			}
		}
		got <- seen
	}()
	cfg := Config{Protocol: "ssh", Width: 1280, Height: 720, Image: []string{"image/webp"}, Timezone: "Europe/Berlin",
		Params: map[string]string{"hostname": "10.0.0.5", "port": "22", "username": "ops", "private-key": "KEY", "public-key": "CERT", "recording-path": "/rec"}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id, err := Handshake(ctx, client, NewReader(client), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if id != "$260d01da-779b-4ee9-afc1-c16bae885cc7" {
		t.Fatalf("id %q", id)
	}
	seen := <-got
	var ops []string
	for _, in := range seen {
		ops = append(ops, in.Opcode)
	}
	if strings.Join(ops, " ") != "select size audio video image timezone connect" {
		t.Fatalf("ops %v", ops)
	}
	if seen[0].Args[0] != "ssh" || strings.Join(seen[1].Args, "x") != "1280x720x96" || seen[4].Args[0] != "image/webp" {
		t.Fatalf("seen %v", seen)
	}
	names := strings.Split(strings.TrimSuffix(strings.SplitN(server[0], ",", 2)[1], ";"), ",")
	conn := seen[len(seen)-1].Args
	if len(conn) != len(names) {
		t.Fatalf("connect has %d values for %d names", len(conn), len(names))
	}
	want := map[string]string{"VERSION_1_5_0": "VERSION_1_5_0", "hostname": "10.0.0.5", "username": "ops", "private-key": "KEY", "public-key": "CERT", "password": ""}
	for i, n := range names {
		name := n[strings.IndexByte(n, '.')+1:]
		if w, ok := want[name]; ok && conn[i] != w {
			t.Errorf("%s = %q, want %q", name, conn[i], w)
		}
	}
}

func TestHandshakeReportsGuacdsError(t *testing.T) {
	client, guacd := net.Pipe()
	defer client.Close()
	go func() {
		defer guacd.Close()
		bufio.NewReader(guacd).ReadString(';')
		io.WriteString(guacd, string(Encode("error", "No such protocol", "512")))
	}()
	_, err := Handshake(context.Background(), client, NewReader(client), Config{Protocol: "vnc"})
	if err == nil || !strings.Contains(err.Error(), "No such protocol") {
		t.Fatalf("%v", err)
	}
}

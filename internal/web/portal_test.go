package web

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// fakeSMTP takes one message and keeps what it was told.
func fakeSMTP(t *testing.T) (string, func() string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	var got strings.Builder
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		rd := bufio.NewReader(c)
		say := func(s string) { c.Write([]byte(s + "\r\n")) }
		say("220 mail.example ESMTP")
		data := false
		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			mu.Lock()
			got.WriteString(line)
			mu.Unlock()
			switch {
			case data && line == ".\r\n":
				data = false
				say("250 queued")
			case data:
			case strings.HasPrefix(line, "EHLO"):
				say("250 mail.example")
			case strings.HasPrefix(line, "DATA"):
				data = true
				say("354 go on")
			case strings.HasPrefix(line, "QUIT"):
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return ln.Addr().String(), func() string {
		mu.Lock()
		defer mu.Unlock()
		return got.String()
	}
}

func TestPortalMail(t *testing.T) {
	addr, got := fakeSMTP(t)
	p := &model.CaptivePortal{Title: "Lobby\r\nBcc: evil@example", SMTPServer: addr, SMTPFrom: "wifi@corp.example"}
	if err := sendPortalCode(p, "guest@example.com", "123456"); err != nil {
		t.Fatal(err)
	}
	msg := got()
	for _, want := range []string{"MAIL FROM:<wifi@corp.example>", "RCPT TO:<guest@example.com>", "Your code is 123456", "Subject: Your code for Lobby  Bcc: evil@example"} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "\r\nBcc:") {
		t.Error("a header was injected through the title")
	}
}

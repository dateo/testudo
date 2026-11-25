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

// TestPortalQuarantinePage: a device in quarantine sees why, since when,
// what to do and the button to ask for a check, and no way to sign in,
// even with every method on and a session of its own.
func TestPortalQuarantinePage(t *testing.T) {
	var b strings.Builder
	v := portalView{Title: "Lobby", Terms: "Be nice.", Vouchers: true, Directory: true, Accept: true, Register: true, SignedIn: true,
		Quarantine: &portalQuarantine{MAC: "3c:7c:3f:12:aa:91", Reason: "malware <found>", Since: "Wed 25 Nov 09:12",
			Remediation: "Run the scanner.\nThen ask for a check."}}
	if err := portalTmpl.Execute(&b, v); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{"This device is in quarantine", "malware &lt;found&gt;", "Wed 25 Nov 09:12", "3c:7c:3f:12:aa:91",
		"Run the scanner.", `action="/portal/check"`, "Ask for a check"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	for _, not := range []string{"/portal/voucher", "/portal/login", "/portal/register", "/portal/accept", "/portal/logout", "You are online"} {
		if strings.Contains(page, not) {
			t.Errorf("a quarantined device is offered %q", not)
		}
	}
}

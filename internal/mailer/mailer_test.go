package mailer

import (
	"bufio"
	"encoding/base64"
	"net"
	"strings"
	"testing"
)

// fakeServer is a mail server on this host that takes one user.
func fakeServer(t *testing.T, user, password string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				rd := bufio.NewReader(c)
				say := func(s string) { c.Write([]byte(s + "\r\n")) }
				say("220 mail.example ESMTP")
				for {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					switch {
					case strings.HasPrefix(line, "EHLO"):
						say("250-mail.example")
						say("250 AUTH PLAIN")
					case strings.HasPrefix(line, "AUTH PLAIN "):
						b, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(line, "AUTH PLAIN ")))
						if string(b) == "\x00"+user+"\x00"+password {
							say("235 ok")
						} else {
							say("535 no")
						}
					case strings.HasPrefix(line, "QUIT"):
						say("221 bye")
						return
					default:
						say("250 ok")
					}
				}
			}()
		}
	}()
	return ln.Addr().String()
}

func TestCheck(t *testing.T) {
	addr := fakeServer(t, "portal", "right")
	if err := Check(addr, "portal", "right"); err != nil {
		t.Fatalf("the right password: %v", err)
	}
	if err := Check(addr, "portal", "wrong"); err == nil {
		t.Error("a wrong password passed")
	}
}

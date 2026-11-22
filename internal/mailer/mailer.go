// Package mailer opens a session with a mail server for the few mails the
// console sends itself, such as a guest portal's registration codes.
package mailer

import (
	"crypto/tls"
	"net"
	"net/smtp"
	"time"
)

// Open dials server (host:port), starts TLS when the server offers it and
// logs in when user is set. A login without TLS is refused unless the
// server is this host. The caller closes the client.
func Open(server, user, password string) (*smtp.Client, error) {
	host, _, err := net.SplitHostPort(server)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialTimeout("tcp", server, 10*time.Second)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			c.Close()
			return nil, err
		}
	}
	if user != "" {
		if err := c.Auth(smtp.PlainAuth("", user, password, host)); err != nil {
			c.Close()
			return nil, err
		}
	}
	return c, nil
}

// Check logs in to server and leaves: the test of a mail login.
func Check(server, user, password string) error {
	c, err := Open(server, user, password)
	if err != nil {
		return err
	}
	return c.Quit()
}

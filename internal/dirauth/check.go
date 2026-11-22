package dirauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
)

// checkUser is the user name a secret check asks for. No server should
// know it; a refusal for it is the answer the check wants.
const checkUser = "testudo-secret-check"

func checkPassword() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// CheckSecret proves the shared secret: it asks for a user no server
// knows and wants a refusal. A server drops a request it cannot verify,
// and an answer signed with another secret is thrown away, so only the
// right secret gets an answer at all.
func (c RADIUS) CheckSecret(ctx context.Context) error {
	_, err := c.Authenticate(ctx, checkUser, checkPassword())
	if err == nil || errors.Is(err, ErrInvalid) {
		return nil
	}
	return fmt.Errorf("no answer signed with this secret (the secret is wrong, the server does not know this node as a client, or it cannot be reached): %w", err)
}

// CheckSecret proves the shared secret: it asks for a user no server
// knows and wants a refusal. Another secret garbles the packets both
// ways, so a readable refusal means the secret is right.
func (c TACACS) CheckSecret(ctx context.Context) error {
	if c.TLS != nil {
		return errors.New("over TLS the shared secret is not used; the certificates are checked at login")
	}
	_, err := c.Authenticate(ctx, checkUser, checkPassword())
	if err == nil || errors.Is(err, ErrInvalid) {
		return nil
	}
	return fmt.Errorf("no readable answer with this secret (the secret is wrong or the server cannot be reached): %w", err)
}

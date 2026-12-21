package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dateo/testudo/internal/push"
	"github.com/dateo/testudo/internal/pushrelay"
)

// cmdPushRelay runs the push relay of ADR 0042: the service that holds
// the app's APNs key, so that nodes need none. dateo runs one; anyone who
// signs the app with their own bundle ID runs their own.
func cmdPushRelay(args []string) error {
	if len(args) == 0 || args[0] != "serve" {
		return errors.New("usage: testudo push-relay serve [flags] (see --help)")
	}
	fs := flag.NewFlagSet("push-relay serve", flag.ExitOnError)
	listen := fs.String("listen", ":8443", "address to listen on")
	dir := fs.String("data", "/var/lib/testudo-push-relay", "directory for the handle key and the registered nodes")
	keyFile := fs.String("apns-key", "", "the app's APNs key file (AuthKey_<KEY ID>.p8)")
	keyID := fs.String("apns-key-id", "", "the APNs key ID")
	teamID := fs.String("apns-team-id", "", "the team ID of the account that signs the app")
	topic := fs.String("topic", push.DefaultTopic, "the app's bundle ID")
	certFile := fs.String("tls-cert", "", "TLS certificate (empty: plain HTTP, for a proxy in front)")
	tlsKey := fs.String("tls-key", "", "TLS key")
	trustProxy := fs.Bool("trust-proxy", false, "take the caller's address from X-Forwarded-For (behind a proxy that sets it)")
	_ = fs.Parse(args[1:])
	if *keyFile == "" || *keyID == "" || *teamID == "" {
		return errors.New("push-relay: give --apns-key, --apns-key-id and --apns-team-id")
	}
	key, err := os.ReadFile(*keyFile)
	if err != nil {
		return err
	}
	snd, err := push.New(push.Config{KeyID: *keyID, TeamID: *teamID, Topic: *topic, Key: key})
	if err != nil {
		return err
	}
	srv, err := pushrelay.New(*dir, snd, pushrelay.Limits{TrustProxy: *trustProxy})
	if err != nil {
		return err
	}
	hs := &http.Server{Addr: *listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx)
	}()
	log.Printf("push-relay: listening on %s for %s", *listen, *topic)
	if *certFile != "" {
		err = hs.ListenAndServeTLS(*certFile, *tlsKey)
	} else {
		err = hs.ListenAndServe()
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("push-relay: %w", err)
}

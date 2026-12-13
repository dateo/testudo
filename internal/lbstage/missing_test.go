package lbstage

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/dateo/testudo/internal/lbrender"
	"github.com/dateo/testudo/internal/netops"
)

type missingProxy struct{}

// ProxyControl behaves as netops.RunProxy without a binary: starting fails,
// stopping does not need one.
func (missingProxy) ProxyControl(mode netops.ProxyMode, _, _ string) error {
	if mode == netops.ProxyStop {
		return nil
	}
	return errors.New("the proxy (traefik) is not installed")
}
func (missingProxy) ProxyState() (string, error) { return "missing", nil }

// TestApplyFailsWithoutTheProxy: with proxy services in the model and no
// Traefik on the node, the stage's apply fails. At boot that keeps the
// start apply from succeeding, /readyz answers 503, and an image update
// that lost Traefik is not blessed: the box boots the old slot (issue #184).
// A model without proxy services still applies.
func TestApplyFailsWithoutTheProxy(t *testing.T) {
	s := &Stage{Runner: missingProxy{}, Dir: t.TempDir(), SecretsDir: t.TempDir()}
	res := lbrender.Result{Static: "entryPoints: {}\n", Files: map[string]string{lbrender.StaticFile: "x", lbrender.DynamicFile: "y"}}
	raw, _ := json.Marshal(res)
	if err := s.Check(context.Background(), raw); err == nil {
		t.Error("check passed without traefik")
	}
	if err := s.Apply(context.Background(), raw); err == nil {
		t.Fatal("apply passed without traefik")
	}
	empty, _ := json.Marshal(lbrender.Result{Empty: true})
	if err := s.Apply(context.Background(), empty); err != nil {
		t.Fatalf("a model without proxy services needs no traefik: %v", err)
	}
}

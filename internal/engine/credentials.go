package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
)

// Credentials (ADR 0007): the values live in the secret store as
// cred-<id>; nothing here returns one to an interface.

func credName(id string) string { return "cred-" + id }

// ReplaceCredential writes a credential's value and returns how to put the
// old one back (when the model change that records it is refused).
func (e *Engine) ReplaceCredential(id string, value []byte) (func(), error) {
	name := credName(id)
	old, oldErr := e.conf.secrets.Get(name)
	if err := e.conf.secrets.Put(name, value); err != nil {
		return nil, err
	}
	return func() {
		if oldErr == nil {
			_ = e.conf.secrets.Put(name, old)
		} else {
			_ = e.conf.secrets.Delete(name)
		}
	}, nil
}

// credentialValue reads a credential's value for a consumer on the node.
func (e *Engine) credentialValue(id string) (string, error) {
	v, err := e.conf.secrets.Get(credName(id))
	if err != nil {
		return "", fmt.Errorf("credential %s has no value on this node", id)
	}
	return string(v), nil
}

// credentialAuth is a credential as an HTTP source presents it.
func (e *Engine) credentialAuth(st *confstore.State, ref model.Ref[model.Credential]) (string, intel.Auth, error) {
	o, ok := st.Get(model.KindCredential, ref.ID)
	if !ok {
		return "", intel.Auth{}, fmt.Errorf("credential %s does not exist", ref.ID)
	}
	c := o.(*model.Credential)
	if c.Expires != "" {
		if t, err := time.Parse("2006-01-02", c.Expires); err == nil && time.Now().After(t.Add(24*time.Hour)) {
			return "", intel.Auth{}, fmt.Errorf("credential %s expired on %s", c.Name, c.Expires)
		}
	}
	v, err := e.credentialValue(c.ID)
	if err != nil {
		return "", intel.Auth{}, err
	}
	return v, intel.Auth{Kind: c.Type, Header: c.Header, Param: c.Param, User: c.Username}, nil
}

// sourcesWithCredentials fills the tokens of intel sources from their
// credentials; a source whose credential cannot be read is left out, with
// the reason logged once per change of it.
func (e *Engine) sourcesWithCredentials(st *confstore.State) []intel.Source {
	byID := map[string]*model.IntelSource{}
	for _, o := range st.List(model.KindIntelSource) {
		byID[o.GetMeta().ID] = o.(*model.IntelSource)
	}
	var out []intel.Source
	for _, src := range intelSources(st) {
		if m := byID[src.ID]; m != nil && m.Credential.ID != "" {
			tok, auth, err := e.credentialAuth(st, m.Credential)
			if err != nil {
				e.credLog("intel source "+src.Name, err)
				continue
			}
			src.Token, src.Auth = tok, auth
		}
		out = append(out, src)
	}
	return out
}

var credLogged = struct {
	sync.Mutex
	m map[string]string
}{m: map[string]string{}}

func (e *Engine) credLog(what string, err error) {
	credLogged.Lock()
	defer credLogged.Unlock()
	if credLogged.m[what] != err.Error() {
		credLogged.m[what] = err.Error()
		log.Printf("credentials: %s: %v", what, err)
	}
}

// DeleteCredential removes a credential's value.
func (e *Engine) DeleteCredential(id string) error {
	if err := e.conf.secrets.Delete(credName(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// credentialIDs lists the credentials of the model.
func credentialIDs(st *confstore.State) map[string]bool {
	ids := map[string]bool{}
	for _, o := range st.List(model.KindCredential) {
		ids[o.GetMeta().ID] = true
	}
	return ids
}

// TestCredential tries a credential the way one object that uses it does:
// an intelligence or signature source fetches its first bytes.
func (e *Engine) TestCredential(ctx context.Context, credID string, user model.Entity) error {
	st := e.conf.store.Current()
	var url string
	switch u := user.(type) {
	case *model.IntelSource:
		url = u.URL
	case *model.IPSRuleSource:
		url = u.URL
	default:
		return fmt.Errorf("a %s cannot be tested from here yet", user.Kind())
	}
	tok, auth, err := e.credentialAuth(st, model.Ref[model.Credential]{ID: credID})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	d := intel.Download{URL: url, Token: tok, Auth: auth, Dir: os.TempDir(), Client: &http.Client{Timeout: 20 * time.Second}, Agent: "testudo-test"}
	got, err := intel.Fetch(ctx, d)
	if err != nil {
		return err
	}
	got.Close()
	return nil
}

// credentialLoop removes the value of a credential when the credential
// leaves the model (deleted, or its creation rolled back). It acts only on
// credentials it saw: a value written ahead of the change that creates its
// credential, here or on another member, is left alone.
func (e *Engine) credentialLoop(ctx context.Context) {
	changes, cancel := e.conf.store.Subscribe(16)
	defer cancel()
	seen := credentialIDs(e.conf.store.Current())
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-changes:
			if !ok {
				return
			}
			now := credentialIDs(e.conf.store.Current())
			for id := range seen {
				if !now[id] {
					if err := e.DeleteCredential(id); err != nil {
						log.Printf("credentials: the value of %s stays: %v", id, err)
					}
				}
			}
			seen = now
		}
	}
}

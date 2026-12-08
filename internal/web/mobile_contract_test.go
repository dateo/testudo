package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/model/schema"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// TestOpenAPIAppRoutesDescribeTheirAuth: every route a device token
// reaches says it takes one and that it answers 401 without; no schema
// has "required": null, which OpenAPI tools refuse (#112).
func TestOpenAPIAppRoutesDescribeTheirAuth(t *testing.T) {
	if bytes.Contains(schema.OpenAPIJSON, []byte(`"required": null`)) {
		t.Error(`openapi.json has "required": null`)
	}
	var doc struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			SecuritySchemes map[string]struct {
				Type, Scheme string
			} `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(schema.OpenAPIJSON, &doc); err != nil {
		t.Fatal(err)
	}
	if sc := doc.Components.SecuritySchemes["deviceToken"]; sc.Type != "http" || sc.Scheme != "bearer" {
		t.Fatalf("deviceToken scheme: %+v", sc)
	}
	for route := range deviceRoutes {
		method, path, _ := strings.Cut(route, " ")
		var op struct {
			Security  []map[string][]string      `json:"security"`
			Responses map[string]json.RawMessage `json:"responses"`
		}
		if err := json.Unmarshal(doc.Paths[path][strings.ToLower(method)], &op); err != nil {
			t.Errorf("%s: %v", route, err)
			continue
		}
		if len(op.Security) != 1 || op.Security[0]["deviceToken"] == nil {
			t.Errorf("%s: security %v, want deviceToken", route, op.Security)
		}
		if op.Responses["401"] == nil {
			t.Errorf("%s: no 401", route)
		}
	}
}

// problemOf fails unless the answer has the status and is a Problem.
func problemOf(t *testing.T, name string, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Errorf("%s: %d, want %d: %s", name, w.Code, want, w.Body)
		return
	}
	var p struct{ Error, Message string }
	if ct := w.Header().Get("Content-Type"); ct != "application/json" || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Error == "" || p.Message == "" {
		t.Errorf("%s: not a Problem: %s %q", name, w.Header().Get("Content-Type"), w.Body)
	}
}

// TestAppRoutesAnswerProblems: the errors of the app's routes are Problem
// JSON as openapi.json says, request and revoke answer the grant as the
// grant list shows it, and permissions are never null (#112).
func TestAppRoutesAnswerProblems(t *testing.T) {
	s, _ := mobileServer(t)
	ctx := context.Background()
	serve := func(name string, r *http.Request, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		s.mux.ServeHTTP(w, r)
		problemOf(t, name, w, want)
	}
	_, tok := pairedPhone(t, s, "alice-phone")

	// Without an access manager, and without a token.
	serve("no access manager", bearer("GET", "/api/v1/me/access/grants", tok), 503)
	serve("no token", bearer("GET", "/api/v1/me", "tmd_nope"), 401)
	serve("bad token signature", jsonReq("POST", "/api/v1/mobile/token", map[string]any{"device_id": "x", "time": time.Now().Unix(), "signature": "x"}), 401)
	serve("bad key", jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": "nope", "platform": "ios", "public_key": "bm90IGEga2V5"}), 400)

	// Alice has no permissions of her own here: [] rather than null.
	var me map[string]any
	if c := do(t, s, bearer("GET", "/api/v1/me", tok), &me); c != 200 {
		t.Fatalf("me: %d", c)
	}
	if _, isList := me["permissions"].([]any); !isList {
		t.Fatalf("permissions: %#v", me["permissions"])
	}

	// With an access manager: alice may change her grants.
	obj, _ := s.modelState().Get(model.KindRole, roleID(t, s, "readers"))
	role := obj.(*model.Role)
	role.Permissions = []string{"access:write"}
	if _, err := s.Engine.ConfigStore().Update(ctx, "test", role, role.Version); err != nil {
		t.Fatal(err)
	}
	_, tok = pairedPhone(t, s, "alice-phone-2")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	if err := db.UpsertPAMGrant(ctx, storage.PAMGrant{ID: "g-alice", User: "alice", ResourceID: "db1", State: pam.StatePending,
		Justification: "mine", TTL: 600, RequestedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	serve("bad body", bearerRaw("POST", "/api/v1/me/access/requests", tok, "{"), 400)
	serve("no policy", bearerJSON("POST", "/api/v1/me/access/requests", tok, map[string]any{"resource_id": "db1", "ttl_sec": 600, "justification": "deploying the release"}), 422)
	serve("unknown grant", bearerJSON("POST", "/api/v1/me/access/grants/g-none/revoke", tok, map[string]any{}), 404)

	var g map[string]any
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-alice/revoke", tok, map[string]any{"reason": "not needed"}), &g); c != 200 {
		t.Fatalf("revoke: %d", c)
	}
	if g["resource_name"] != "prod-db" || g["state"] != pam.StateRevoked {
		t.Fatalf("the revoked grant: %v", g)
	}
	for _, k := range []string{"peer_ips", "capture_id", "broker_ref"} {
		if v, ok := g[k]; ok && v != nil && v != "" {
			t.Errorf("%s: %v", k, v)
		}
	}
	serve("revoking an ended grant", bearerJSON("POST", "/api/v1/me/access/grants/g-alice/revoke", tok, map[string]any{}), 409)
}

func bearerRaw(method, path, tok, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+tok)
	return r
}

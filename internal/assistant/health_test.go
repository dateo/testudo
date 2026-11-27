package assistant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func states(h Health) string {
	var b strings.Builder
	for _, c := range h.Checks {
		b.WriteString(c.ID + "=" + c.State + " ")
	}
	return strings.TrimSpace(b.String())
}

// The health view walks the chain: node settings, model, address, the
// endpoint answering; the probe asks a question with a tool.
func TestHealth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]string{"id": "small"}}})
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant",
				"tool_calls": []any{map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": "report", "arguments": `{"word":"testudo"}`}}}}}},
				"usage": map[string]int{"prompt_tokens": 30, "completion_tokens": 5}})
		}
	}))
	defer srv.Close()
	st := local()
	st.Endpoint.URL = srv.URL + "/v1"
	st.LocalOnly = true
	st.SettingsID, st.SettingsName = "ns-1", "scan-lab"
	s, _, _ := service(t, st, nil)
	s.Client = nil // the real client, against the test server
	h := s.Health(context.Background(), true)
	if got := states(h); got != "settings=ok model=ok address=ok reach=ok" {
		t.Fatalf("checks %s: %+v", got, h.Checks)
	}
	if h.Probe == nil || !h.Probe.OK || !h.Probe.Tools {
		t.Fatalf("probe %+v", h.Probe)
	}
	if h.Usage == nil || h.Usage.TurnsPerHour != 60 {
		t.Fatalf("usage %+v", h.Usage)
	}

	// The model asked for is not offered.
	st.Endpoint.Model = "other"
	s.Settings = func() Settings { return st }
	if got := states(s.Health(context.Background(), false)); got != "settings=ok model=ok address=ok reach=warn" {
		t.Fatalf("a model not offered: %s", got)
	}

	// Nothing listens.
	srv.Close()
	if got := states(s.Health(context.Background(), false)); !strings.HasSuffix(got, "reach=fail") {
		t.Fatalf("an endpoint that does not answer: %s", got)
	}

	// The site's node settings choose no model; the models there are named.
	off := Settings{Site: "hq", SettingsID: "ns-1", SettingsName: "scan-lab", Off: "No model is set up for the assistant.",
		Endpoints: []model.AIEndpoint{{Meta: model.Meta{Name: "spark"}, Enabled: false}}}
	s.Settings = func() Settings { return off }
	h = s.Health(context.Background(), true)
	if got := states(h); got != "settings=fail model=fail" || !strings.Contains(h.Checks[0].Text, "scan-lab apply on this node") ||
		!strings.Contains(h.Checks[1].Text, "spark (off)") || h.Checks[0].Link != "#/node-settings?open=ns-1" {
		t.Fatalf("not set up: %s %+v", got, h.Checks)
	}
	if h.Probe != nil {
		t.Fatal("the model was asked although none is chosen")
	}
}

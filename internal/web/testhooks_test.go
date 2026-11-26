package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTestHooksPushLiveData(t *testing.T) {
	h := &liveHub{subs: map[chan []byte]func(string) bool{}}
	s := &Server{live: h}
	ch := make(chan []byte, 1)
	h.subs[ch] = nil
	w := httptest.NewRecorder()
	s.handleTestLivePush(w, httptest.NewRequest("POST", "/api/test/live-push", strings.NewReader(`{"flows":[{"a":"10.0.0.1"}]}`)))
	if w.Code != http.StatusNoContent {
		t.Fatalf("push: %d %s", w.Code, w.Body)
	}
	msg := string(<-ch)
	if !strings.HasPrefix(msg, "event: patch\n") || !strings.Contains(msg, `"10.0.0.1"`) {
		t.Errorf("message %q", msg)
	}
	if !json.Valid(h.parts["flows"]) {
		t.Error("the part is not kept for the next subscriber")
	}
	w = httptest.NewRecorder()
	s.handleTestLivePush(w, httptest.NewRequest("POST", "/api/test/live-push", strings.NewReader(`[1]`)))
	if w.Code != http.StatusBadRequest {
		t.Errorf("not an object: %d", w.Code)
	}
}

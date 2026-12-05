package web

import (
	"net/http"

	"github.com/dateo/testudo/internal/engine"
)

// handleWiFiRoaming is this node's Wi-Fi roaming groups now
// (docs/decisions/0039-wifi-roaming.md, R8): each member's access point
// as the members report it, and the clients that moved between them.
func (s *Server) handleWiFiRoaming(w http.ResponseWriter, r *http.Request) {
	out := []engine.RoamGroupStatus{}
	if s.Engine != nil {
		if list := s.Engine.WiFiRoaming(); list != nil {
			out = list
		}
	}
	writeJSONResp(w, out)
}

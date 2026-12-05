package confapi

import (
	"errors"
	"net/http"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/wifiprofile"
)

// wifiAppleProfile serves the Apple configuration profile of an Enterprise
// Wi-Fi network (docs/decisions/0037-wifi-access-point.md W13) to whoever
// may read the network: an administrator hands it out (mail, device
// management). It holds no secret.
func (s *Server) wifiAppleProfile(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindWiFiNetwork))
	e, ok := s.readable(w, r, info)
	if !ok {
		return
	}
	p, err := wifiprofile.Apple(s.Store.Current(), e.GetMeta().ID)
	if err != nil {
		code := http.StatusUnprocessableEntity
		if errors.Is(err, wifiprofile.ErrNotEnterprise) {
			code = http.StatusConflict
		}
		fail(w, code, "unavailable", err.Error())
		return
	}
	w.Header().Set("Content-Type", wifiprofile.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+p.Name+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(p.Data)
}

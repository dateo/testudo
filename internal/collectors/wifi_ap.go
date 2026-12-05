package collectors

import (
	"fmt"
	"sort"
	"time"

	"github.com/mdlayher/wifi"

	"github.com/dateo/testudo/internal/events"
)

// A radio in access-point mode (hostapd, docs/decisions/0037-wifi-access-point.md):
// its clients, how busy its channel is, and the anomalies of an access
// point. The functions here are pure, for the tests.

// surveyTotals are the in-use channel's cumulative counters of a survey.
type surveyTotals struct {
	Active, Busy time.Duration
}

// apStations maps nl80211's station records to the clients of an access
// point, sorted by MAC.
func apStations(stas []*wifi.StationInfo) []WiFiStation {
	out := make([]WiFiStation, 0, len(stas))
	for _, st := range stas {
		if st == nil {
			continue
		}
		w := WiFiStation{
			Signal: float64(st.Signal), SignalAvg: float64(st.SignalAverage),
			Retries: uint64(st.TransmitRetries), TxFailed: uint64(st.TransmitFailed),
			RxBytes: uint64(st.ReceivedBytes), TxBytes: uint64(st.TransmittedBytes),
			Connected: st.Connected, Inactive: st.Inactive,
		}
		if st.HardwareAddr != nil {
			w.MAC = st.HardwareAddr.String()
		}
		if st.TransmitBitrate > 0 {
			w.TXBitrateM = float64(st.TransmitBitrate) / 1e6
		}
		if st.ReceiveBitrate > 0 {
			w.RXBitrateM = float64(st.ReceiveBitrate) / 1e6
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MAC < out[j].MAC })
	return out
}

// inUse picks the survey record of the channel the radio sends on: the
// one the kernel marks in use, else the one on freq. Its counters and its
// noise; ok is false when the driver reports none. nl80211's "active
// time" is SurveyInfo.ChannelTime (the library leaves ChannelTimeActive
// empty).
func inUse(sv []*wifi.SurveyInfo, freq int) (t surveyTotals, noise float64, ok bool) {
	active := func(x *wifi.SurveyInfo) time.Duration {
		if x.ChannelTime > 0 {
			return x.ChannelTime
		}
		return x.ChannelTimeActive
	}
	pick := func(match func(*wifi.SurveyInfo) bool) (surveyTotals, float64, bool) {
		for _, x := range sv {
			if x == nil || !match(x) || active(x) <= 0 {
				continue
			}
			return surveyTotals{Active: active(x), Busy: x.ChannelTimeBusy}, float64(x.Noise), true
		}
		return surveyTotals{}, 0, false
	}
	if t, noise, ok = pick(func(x *wifi.SurveyInfo) bool { return x.InUse }); ok {
		return t, noise, ok
	}
	if freq <= 0 {
		return surveyTotals{}, 0, false
	}
	return pick(func(x *wifi.SurveyInfo) bool { return x.Frequency == freq })
}

// busyPct is the share of the time between two surveys the channel was
// busy. ok is false when the counters did not move or went back (a
// restart of hostapd or the driver resets them).
func busyPct(prev, cur surveyTotals) (pct float64, ok bool) {
	da, db := cur.Active-prev.Active, cur.Busy-prev.Busy
	if da <= 0 || db < 0 {
		return 0, false
	}
	pct = float64(db) / float64(da) * 100
	if pct > 100 {
		pct = 100
	}
	return pct, true
}

// weakStations are the clients whose signal is below the threshold, by
// MAC. A client with no signal reported is not weak.
func weakStations(st []WiFiStation, min float64) map[string]float64 {
	out := map[string]float64{}
	for _, s := range st {
		if s.Signal != 0 && s.Signal < min {
			out[s.MAC] = s.Signal
		}
	}
	return out
}

// apAnomalies compares two ticks of an access-point radio. Each condition
// is reported when it starts, not on every tick: the radio stopped (or
// started) sending, the channel became busy, a client became weak.
func apAnomalies(iface string, prev, cur wifiSnap, minSignal, busyThreshold float64) []events.AnomalyPayload {
	var out []events.AnomalyPayload
	add := func(sev events.Severity, format string, a ...any) {
		out = append(out, events.AnomalyPayload{Severity: string(sev), Message: fmt.Sprintf(format, a...)})
	}
	switch {
	case prev.ap && !cur.ap:
		add(events.SevWarn, "%s stopped sending as an access point", iface)
		return out
	case !prev.ap && cur.ap:
		add(events.SevInfo, "%s sends as an access point", iface)
	}
	busy := func(w wifiSnap) bool { return w.surveyOK && w.busy >= busyThreshold }
	if busy(cur) && !busy(prev) {
		add(events.SevWarn, "%s channel busy %.0f%% (threshold %.0f%%): other networks or interference share it", iface, cur.busy, busyThreshold)
	}
	macs := make([]string, 0, len(cur.weak))
	for mac := range cur.weak {
		if _, was := prev.weak[mac]; !was {
			macs = append(macs, mac)
		}
	}
	sort.Strings(macs)
	for _, mac := range macs {
		sev := events.SevInfo
		if cur.weak[mac] < minSignal-15 {
			sev = events.SevWarn
		}
		add(sev, "%s client %s weak: %.0f dBm (threshold %.0f)", iface, mac, cur.weak[mac], minSignal)
	}
	return out
}

// APScore grades an access point 0 to 100 for the network quality grade:
// how busy its channel is (30 % or less is 100, 90 % is 0) and how well
// its clients hear it (their median signal, -60 dBm great, -90 unusable).
// ok is false when there is nothing to grade (no survey, no clients).
func APScore(s WiFiSnapshot) (score int, ok bool) {
	clamp := func(v float64) int {
		switch {
		case v < 0:
			return 0
		case v > 100:
			return 100
		}
		return int(v + 0.5)
	}
	var comps []int
	if s.SurveyOK {
		comps = append(comps, clamp(100-(s.ChannelBusyPct-30)*100/60))
	}
	var sig []float64
	for _, st := range s.Stations {
		if st.Signal != 0 {
			sig = append(sig, st.Signal)
		}
	}
	if len(sig) > 0 {
		sort.Float64s(sig)
		comps = append(comps, clamp((sig[len(sig)/2]+90)/30*100))
	}
	if len(comps) == 0 {
		return 0, false
	}
	sum := 0
	for _, c := range comps {
		sum += c
	}
	return clamp(float64(sum) / float64(len(comps))), true
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dateo/testudo/internal/collectors"
	"github.com/dateo/testudo/internal/engine"
)

// wifiTab is the dedicated wireless view: one rich card per radio with a
// computed link-quality grade, a signal-history sparkline, and the full set of
// nl80211/iw counters. It exists so wireless health is a first-class surface
// rather than a strip on the Dashboard / a section buried in Health.
type wifiTab struct {
	eng  *engine.Engine
	wifi []collectors.WiFiSnapshot
}

func newWiFiTab(eng *engine.Engine) *wifiTab { return &wifiTab{eng: eng} }

func (t *wifiTab) Title() string    { return "WiFi" }
func (t *wifiTab) ShortKey() string { return "" } // jump via `:wifi`
func (t *wifiTab) Init() tea.Cmd    { return nil }
func (t *wifiTab) HelpHints() []KeyHint {
	return []KeyHint{{Key: "PgUp/PgDn", Desc: "scroll radios"}}
}

func (t *wifiTab) Update(msg tea.Msg) tea.Cmd {
	switch msg.(type) {
	case slowTickMsg, tickMsg:
		if wc := t.eng.WiFi(); wc != nil {
			t.wifi = wc.Snapshot()
		}
	}
	return nil
}

func (t *wifiTab) View(w, h int) string {
	innerW := w - 6
	var b strings.Builder
	b.WriteString(headerStyle.Render("WiFi · wireless link quality"))
	b.WriteString("\n\n")

	if len(t.wifi) == 0 {
		b.WriteString(subtitleStyle.Render("  no wireless interfaces found in /sys/class/net (no NICs registered as wifi)"))
		return boxStyle.Render(b.String())
	}

	associated := t.wifi[:0:0]
	idle := t.wifi[:0:0]
	aps := t.wifi[:0:0]
	anyData := false
	for _, s := range t.wifi {
		if s.Source != "" && s.Source != "none" {
			anyData = true
		}
		if s.AP {
			aps = append(aps, s)
		} else if s.Associated {
			associated = append(associated, s)
		} else {
			idle = append(idle, s)
		}
	}
	if !anyData {
		b.WriteString(subtitleStyle.Render("  no wifi backend reachable - nl80211 needs CAP_NET_ADMIN; run testudo with sudo or grant `setcap cap_net_admin+ep`"))
		b.WriteString("\n\n")
	}

	for _, s := range aps {
		renderAPCard(&b, innerW, s)
		b.WriteString("\n")
	}

	for _, s := range associated {
		renderWiFiCard(&b, innerW, s)
		// Computed link-quality grade (RSSI + SNR + TX-failure blend) - the same
		// signal that feeds the Network Quality grade, surfaced per radio.
		score := scoreWiFi([]collectors.WiFiSnapshot{s}).Score
		letter, verdict := letterAndVerdict(score)
		col := gradeColor(score)
		grade := lipgloss.NewStyle().Bold(true).Foreground(col).
			Render(fmt.Sprintf("%d/100 (%s)", score, letter))
		b.WriteString("  " + dimStyle.Render("Quality") + "      " + grade +
			"  " + dimStyle.Render("· "+verdict) + "\n")
		// Signal-history sparkline from the aggregator's dBm series, shifted to
		// a higher-is-better magnitude for the plot.
		if samples := t.eng.Aggregator().Series("wifi:signal:" + s.Iface); len(samples) > 1 {
			vals := make([]float64, len(samples))
			for i, dBm := range samples {
				vals[i] = 100 + dBm // -60 dBm -> 40, higher is better
			}
			plotW := innerW - 18
			if plotW < 8 {
				plotW = 8
			}
			spark := sparkline(vals, plotW)
			b.WriteString("  " + dimStyle.Render("Signal·hist") + " " +
				rowStyle.Render(spark) + "\n")
		}
		b.WriteString("\n")
	}
	if len(associated) == 0 && len(aps) == 0 {
		b.WriteString(subtitleStyle.Render("  no associated radios · all wireless NICs are unassociated"))
		b.WriteString("\n")
	}

	if len(idle) > 0 {
		names := make([]string, 0, len(idle))
		for _, s := range idle {
			names = append(names, s.Iface)
		}
		b.WriteString("  " + dimStyle.Render("unassociated radios: ") +
			warnStyle.Render(strings.Join(names, ", ")) + "\n")
	}

	return boxStyle.Render(b.String())
}

// renderAPCard draws a radio that sends as an access point (hostapd): the
// network, the channel and how busy it is, the grade, and its clients by
// MAC.
func renderAPCard(b *strings.Builder, innerW int, s collectors.WiFiSnapshot) {
	b.WriteString(fmt.Sprintf("  %s · %s %s\n", titleStyle.Render(s.Iface), okStyle.Render("access point"), dimStyle.Render(s.HWAddr)))
	widths := []int{12, innerW - 14}
	row := func(k, v string) {
		b.WriteString("  " + renderTableRow(innerW, widths, dimStyle.Render(k), v) + "\n")
	}
	ssid := s.SSID
	if ssid == "" {
		ssid = "(unknown)"
	}
	row("SSID", ssid)
	if s.Frequency > 0 {
		row("Channel", fmt.Sprintf("%d · %d MHz wide · %d MHz · %s", s.Channel, s.ChannelWMHz, s.Frequency, s.Band))
	}
	if s.SurveyOK {
		v := fmt.Sprintf("%.0f%%", s.ChannelBusyPct)
		if s.ChannelBusyPct >= 70 {
			v = warnStyle.Render(v)
		}
		if s.Noise != 0 {
			v += dimStyle.Render(fmt.Sprintf(" · noise %.0f dBm", s.Noise))
		}
		row("Busy", v)
	}
	if sc, ok := collectors.APScore(s); ok {
		letter, verdict := letterAndVerdict(sc)
		row("Quality", lipgloss.NewStyle().Bold(true).Foreground(gradeColor(sc)).Render(fmt.Sprintf("%d/100 (%s)", sc, letter))+"  "+dimStyle.Render("· "+verdict))
	}
	row("Clients", fmt.Sprintf("%d", len(s.Stations)))
	for _, c := range s.Stations {
		sig := dimStyle.Render("-")
		if c.Signal != 0 {
			st := okStyle
			switch {
			case c.Signal < -85:
				st = errStyle
			case c.Signal < -75:
				st = warnStyle
			}
			sig = st.Render(fmt.Sprintf("%.0f dBm", c.Signal))
		}
		b.WriteString(fmt.Sprintf("    %s  %s  %s  %s\n", rowStyle.Render(c.MAC), sig,
			dimStyle.Render(fmt.Sprintf("%.0f/%.0f Mbit/s", c.TXBitrateM, c.RXBitrateM)),
			dimStyle.Render("rx "+fmtBytes(c.RxBytes)+" tx "+fmtBytes(c.TxBytes))))
	}
}

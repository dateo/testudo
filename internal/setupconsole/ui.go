package setupconsole

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Refresh is how often the screen reads the ports and the model again.
const Refresh = 3 * time.Second

// BlinkSeconds is how long a port blinks.
const BlinkSeconds = 10

// Deps are what the screen acts through; tests replace them.
type Deps struct {
	Version  string
	Gather   func() Snapshot
	Identify func(dev string, seconds int) error
	Password func() (string, error)
	Address  func(f *Iface, next string) error
}

type mode int

const (
	modeNormal mode = iota
	modeConfirmPassword
	modeShowPassword
	modeAddress
)

// Model is the console's screen.
type Model struct {
	d        Deps
	snap     Snapshot
	loaded   bool
	sel      int
	mode     mode
	input    string
	password string
	note     string // the last outcome, one line
	noteErr  bool
	blinking string
	busy     bool
	width    int
}

type snapMsg Snapshot
type tickMsg struct{}
type doneMsg struct {
	note string
	err  error
}
type passwordMsg struct {
	pw  string
	err error
}

// New makes the screen.
func New(d Deps) Model { return Model{d: d} }

func (m Model) gather() tea.Cmd { return func() tea.Msg { return snapMsg(m.d.Gather()) } }

func tick() tea.Cmd { return tea.Tick(Refresh, func(time.Time) tea.Msg { return tickMsg{} }) }

// Init reads the first snapshot.
func (m Model) Init() tea.Cmd { return tea.Batch(m.gather(), tick()) }

func (m Model) port() *Port {
	if m.sel >= 0 && m.sel < len(m.snap.Ports) {
		return &m.snap.Ports[m.sel]
	}
	return nil
}

// Update handles keys and results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case snapMsg:
		m.snap, m.loaded = Snapshot(msg), true
		if m.sel >= len(m.snap.Ports) {
			m.sel = max(0, len(m.snap.Ports)-1)
		}
	case tickMsg:
		return m, tea.Batch(m.gather(), tick())
	case doneMsg:
		m.busy, m.blinking = false, ""
		m.note, m.noteErr = msg.note, msg.err != nil
		if msg.err != nil {
			m.note = msg.err.Error()
		}
		return m, m.gather()
	case passwordMsg:
		m.busy = false
		if msg.err != nil {
			m.mode, m.note, m.noteErr = modeNormal, msg.err.Error(), true
			return m, nil
		}
		m.mode, m.password = modeShowPassword, msg.pw
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeShowPassword:
		// Any key hides it: the password is shown once.
		m.mode, m.password = modeNormal, ""
		m.note, m.noteErr = "The new password is set. Sign in as "+AdminUser+" and change it under your user.", false
		return m, nil
	case modeConfirmPassword:
		switch k.String() {
		case "y", "Y":
			m.busy = true
			return m, func() tea.Msg { pw, err := m.d.Password(); return passwordMsg{pw, err} }
		default:
			m.mode, m.note = modeNormal, ""
		}
		return m, nil
	case modeAddress:
		switch k.Type {
		case tea.KeyEsc:
			m.mode, m.input = modeNormal, ""
		case tea.KeyEnter:
			p := m.port()
			if p == nil || p.Iface == nil {
				m.mode = modeNormal
				return m, nil
			}
			f, in := p.Iface, m.input
			m.mode, m.input, m.busy = modeNormal, "", true
			m.note, m.noteErr = "Applying "+in+" to "+p.Device+" …", false
			return m, func() tea.Msg {
				err := m.d.Address(f, in)
				return doneMsg{fmt.Sprintf("%s has the address %s.", f.Device, in), err}
			}
		case tea.KeyBackspace:
			if m.input != "" {
				m.input = m.input[:len(m.input)-1]
			}
		case tea.KeyRunes:
			for _, r := range k.Runes {
				if strings.ContainsRune("0123456789./", r) && len(m.input) < 18 {
					m.input += string(r)
				}
			}
		}
		return m, nil
	}
	switch k.String() {
	case "up", "k":
		if m.sel > 0 {
			m.sel--
		}
	case "down", "j":
		if m.sel < len(m.snap.Ports)-1 {
			m.sel++
		}
	case "b":
		if p := m.port(); p != nil && m.blinking == "" {
			dev := p.Device
			m.blinking, m.note, m.noteErr = dev, "", false
			return m, func() tea.Msg {
				err := m.d.Identify(dev, BlinkSeconds)
				return doneMsg{dev + " blinked.", err}
			}
		}
	case "p":
		if m.snap.Daemon != nil {
			m.note, m.noteErr = "Testudo is not answering yet; try again in a moment.", true
			return m, nil
		}
		m.mode = modeConfirmPassword
	case "a":
		p := m.port()
		switch {
		case m.snap.Daemon != nil:
			m.note, m.noteErr = "Testudo is not answering yet; try again in a moment.", true
		case p == nil || p.Iface == nil:
			m.note, m.noteErr = "This port has no interface in the configuration; set it up in the Web UI.", true
		case p.Iface.DHCP || len(p.Iface.Addresses) != 1:
			m.note, m.noteErr = "Only a port with one fixed address can be readdressed here; use the Web UI.", true
		default:
			m.mode, m.input, m.note = modeAddress, p.Iface.Addresses[0], ""
		}
	case "r", "ctrl+l":
		return m, m.gather()
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

var (
	title  = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	head   = lipgloss.NewStyle().Bold(true)
	dim    = lipgloss.NewStyle().Faint(true)
	good   = lipgloss.NewStyle().Bold(true)
	bad    = lipgloss.NewStyle().Bold(true).Underline(true)
	choice = lipgloss.NewStyle().Reverse(true)
)

// View draws the screen. It keeps to what the Linux console's font has.
func (m Model) View() string {
	var b strings.Builder
	host := m.snap.Host
	if host == "" {
		host = "testudo"
	}
	fmt.Fprintf(&b, "%s  %s\n\n", title.Render("Testudo "+m.d.Version), host)
	if !m.loaded {
		b.WriteString("Reading the ports …\n")
		return b.String()
	}
	if m.mode == modeShowPassword {
		fmt.Fprintf(&b, "%s\n\n    user      %s\n    password  %s\n\n", head.Render("New password"), AdminUser, good.Render(m.password))
		b.WriteString("Write it down now: it is shown once. Any key hides it.\n")
		return b.String()
	}

	fmt.Fprintln(&b, head.Render("Web UI"))
	switch {
	case len(m.snap.Console) > 0:
		for _, u := range m.snap.Console {
			fmt.Fprintf(&b, "    %s\n", good.Render(u))
		}
	default:
		b.WriteString("    no address yet on a port it is reachable from\n")
	}
	if m.snap.SetupCode != "" {
		fmt.Fprintf(&b, "\n%s  %s\n    %s\n", head.Render("Setup code"), good.Render(m.snap.SetupCode),
			"Open the Web UI and type it to make the first administrator.")
	}
	if err := m.snap.Daemon; err != nil {
		why := err.Error()
		if strings.Contains(why, "is not running here") {
			why = "it is not running yet (or still starting)"
		}
		fmt.Fprintf(&b, "    %s\n", bad.Render("Testudo is not answering: "+why))
	}
	fmt.Fprintf(&b, "\n%s\n", head.Render(fmt.Sprintf("  %-10s %-6s %-9s %-17s %-8s %s", "PORT", "LINK", "SPEED", "MAC", "ZONE", "ADDRESS")))
	if len(m.snap.Ports) == 0 {
		b.WriteString("    no Ethernet ports found\n")
	}
	for i, p := range m.snap.Ports {
		speed := "-"
		if p.SpeedMbps > 0 {
			speed = fmt.Sprintf("%d Mb/s", p.SpeedMbps)
			if p.SpeedMbps >= 1000 && p.SpeedMbps%1000 == 0 {
				speed = fmt.Sprintf("%d Gb/s", p.SpeedMbps/1000)
			}
		}
		zone, addr := p.Zone, strings.Join(p.Addrs, " ")
		if zone == "" {
			zone = "-"
		}
		if p.Iface != nil && p.Iface.DHCP {
			if addr == "" {
				addr = "waiting for DHCP"
			}
			addr += " (DHCP)"
		}
		if addr == "" {
			addr = "-"
		}
		if p.Admin {
			addr += "  [admin]"
		}
		line := fmt.Sprintf("  %-10s %-6s %-9s %-17s %-8s %s", p.Device, p.Link, speed, p.MAC, zone, addr)
		if p.Device == m.blinking {
			line += "  << blinking"
		}
		if i == m.sel {
			line = choice.Render(line)
		}
		fmt.Fprintln(&b, line)
	}
	b.WriteString("\n")
	switch m.mode {
	case modeConfirmPassword:
		fmt.Fprintf(&b, "Give %s a new random password? The old one stops working.  [y / any other key]\n", AdminUser)
	case modeAddress:
		fmt.Fprintf(&b, "New address for %s: %s_\n", m.port().Device, m.input)
		fmt.Fprintln(&b, dim.Render("Enter applies (DHCP on the port moves along), Esc cancels."))
	default:
		if m.note != "" {
			if m.noteErr {
				fmt.Fprintln(&b, bad.Render(m.note))
			} else {
				fmt.Fprintln(&b, m.note)
			}
		}
		fmt.Fprintln(&b, dim.Render("up/down choose a port   b blink it   a set its address   p new admin password   r refresh"))
	}
	return b.String()
}

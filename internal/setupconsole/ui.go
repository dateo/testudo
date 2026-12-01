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
	// HostAccount makes a break-glass host account (HostAccounts.Create).
	HostAccount func(name, password string) error
}

type mode int

const (
	modeNormal mode = iota
	modeConfirmPassword
	modeShowPassword
	modeAddress
	modeHostName  // a break-glass account: its name
	modeHostPass  // its password
	modeHostPass2 // the password again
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
	hostName string // the break-glass account being made
	hostPass string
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
	case modeHostName, modeHostPass, modeHostPass2:
		return m.hostKey(k)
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
	case "h":
		m.mode, m.input, m.hostName, m.hostPass, m.note = modeHostName, "", "", "", ""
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
	for _, u := range m.snap.Uplinks {
		got := "waiting for an address by DHCP"
		if u.Addr != "" {
			got = u.Addr
			if u.Gateway != "" {
				got += " from " + u.Gateway
				if u.Router != "" {
					got += " (" + u.Router + ")"
				}
			}
		}
		fmt.Fprintf(&b, "\n%s  %s %s\n", head.Render("Uplink"), u.Device, got)
		if u.Clash != "" {
			fix := "give the other port another network"
			if dev, net, ok := strings.Cut(u.Suggest, " "); ok {
				fix = "give " + dev + " another network, such as " + net + " (choose it, key a)"
			}
			fmt.Fprintf(&b, "    %s\n    %s\n", bad.Render(u.Clash+": nothing gets through."), fix)
		}
	}
	if len(m.snap.BreakGlass) > 0 {
		fmt.Fprintf(&b, "\n%s  %s\n", head.Render("Break-glass"), strings.Join(m.snap.BreakGlass, ", "))
	} else {
		fmt.Fprintf(&b, "\n%s  %s\n", head.Render("Break-glass"), "no host account yet: press h to make one, the way in when the Web UI's users fail")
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
	case modeHostName, modeHostPass, modeHostPass2:
		if m.note != "" && m.noteErr {
			fmt.Fprintln(&b, bad.Render(m.note))
		}
		switch m.mode {
		case modeHostName:
			fmt.Fprintf(&b, "Break-glass account, a host user in %s.  Name: %s_\n", AdminGroup, m.input)
		case modeHostPass:
			fmt.Fprintf(&b, "Password for %s (%d characters or more): %s_\n", m.hostName, MinHostPassword, strings.Repeat("*", len([]rune(m.input))))
		default:
			fmt.Fprintf(&b, "The password for %s again: %s_\n", m.hostName, strings.Repeat("*", len([]rune(m.input))))
		}
		fmt.Fprintln(&b, dim.Render("Enter goes on, Esc cancels. It signs in to the Web UI and over SSH from the LAN when the Web UI's own users fail."))
	default:
		if m.note != "" {
			if m.noteErr {
				fmt.Fprintln(&b, bad.Render(m.note))
			} else {
				fmt.Fprintln(&b, m.note)
			}
		}
		fmt.Fprintln(&b, dim.Render("up/down choose a port   b blink it   a set its address   p new admin password   h break-glass account   r refresh"))
	}
	return b.String()
}

// hostKey takes the keys while a break-glass account is being made: its
// name, then its password twice, never shown.
func (m Model) hostKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyEsc:
		m.mode, m.input, m.hostName, m.hostPass = modeNormal, "", "", ""
		return m, nil
	case tea.KeyBackspace:
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
		return m, nil
	case tea.KeyRunes, tea.KeySpace:
		add := string(k.Runes)
		if k.Type == tea.KeySpace {
			add = " "
			if m.mode == modeHostName {
				return m, nil // no spaces in a user name
			}
		}
		if len([]rune(m.input)) < 128 {
			m.input += add
		}
		return m, nil
	case tea.KeyEnter:
	default:
		return m, nil
	}
	switch m.mode {
	case modeHostName:
		if err := ParseHostUser(m.input); err != nil {
			m.note, m.noteErr = err.Error(), true
			return m, nil
		}
		m.hostName, m.input, m.note, m.mode = m.input, "", "", modeHostPass
	case modeHostPass:
		if len([]rune(m.input)) < MinHostPassword {
			m.note, m.noteErr = fmt.Sprintf("The password has at least %d characters.", MinHostPassword), true
			m.input = ""
			return m, nil
		}
		m.hostPass, m.input, m.note, m.mode = m.input, "", "", modeHostPass2
	case modeHostPass2:
		if m.input != m.hostPass {
			m.note, m.noteErr = "The two passwords differ; type it again.", true
			m.input, m.hostPass, m.mode = "", "", modeHostPass
			return m, nil
		}
		name, pw := m.hostName, m.hostPass
		m.mode, m.input, m.hostName, m.hostPass, m.busy = modeNormal, "", "", "", true
		m.note, m.noteErr = "Making the host account "+name+" …", false
		return m, func() tea.Msg {
			err := m.d.HostAccount(name, pw)
			return doneMsg{fmt.Sprintf("%s is a break-glass account: it signs in to the Web UI and over SSH from the LAN.", name), err}
		}
	}
	return m, nil
}

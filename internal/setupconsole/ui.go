package setupconsole

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Refresh is how often the screen reads the ports and the model again.
const Refresh = 3 * time.Second

// repaintEvery is how many refreshes go by before the screen is drawn
// anew from scratch (30 s).
const repaintEvery = 10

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

// Model is the console's screen: panels for the Web UI, the setup code
// and the uplink, the ports as a table, an input line while something is
// typed, and the keys at the bottom. It keeps to the 16 colours and the
// line-drawing characters of the Linux console's built-in font (code
// page 437): no rounded corners, no ellipsis, no braille spinner.
type Model struct {
	d        Deps
	snap     Snapshot
	loaded   bool
	mode     mode
	password string
	hostName string // the break-glass account being made
	hostPass string
	note     string // the last outcome, one line
	noteErr  bool
	blinking string
	busy     bool
	width    int
	height   int
	ticks    int // refreshes since the screen was last drawn anew

	ports table.Model
	input textinput.Model
	spin  spinner.Model
	help  help.Model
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

// The palette: ANSI colours 0 to 15, which the Linux console has.
var (
	cAccent = lipgloss.Color("6")  // cyan
	cGood   = lipgloss.Color("10") // bright green
	cBad    = lipgloss.Color("9")  // bright red
	cWarn   = lipgloss.Color("11") // bright yellow
	cDim    = lipgloss.Color("8")  // grey
	cText   = lipgloss.Color("15") // white
	cInk    = lipgloss.Color("0")  // black

	titleBar = lipgloss.NewStyle().Bold(true).Foreground(cInk).Background(cAccent).Padding(0, 1)
	hostTag  = lipgloss.NewStyle().Foreground(cInk).Background(cDim).Padding(0, 1)
	head     = lipgloss.NewStyle().Bold(true).Foreground(cText)
	dim      = lipgloss.NewStyle().Foreground(cDim)
	good     = lipgloss.NewStyle().Bold(true).Foreground(cGood)
	bad      = lipgloss.NewStyle().Bold(true).Foreground(cBad)
	warn     = lipgloss.NewStyle().Bold(true).Foreground(cWarn)
	loud     = lipgloss.NewStyle().Bold(true).Foreground(cWarn)
	link     = lipgloss.NewStyle().Bold(true).Foreground(cAccent)
)

// keyMap are the screen's keys, for the help line.
type keyMap struct{ Move, Blink, Address, Password, Host, Refresh key.Binding }

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Move, k.Blink, k.Address, k.Password, k.Host, k.Refresh}
}
func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys_ = keyMap{
	Move:     key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("↑↓", "port")),
	Blink:    key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "blink")),
	Address:  key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "address")),
	Password: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "admin password")),
	Host:     key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "break-glass")),
	Refresh:  key.NewBinding(key.WithKeys("r", "ctrl+l"), key.WithHelp("r", "refresh")),
}

// New makes the screen.
func New(d Deps) Model {
	t := table.New(table.WithFocused(true), table.WithStyles(table.Styles{
		Header:   lipgloss.NewStyle().Bold(true).Foreground(cAccent).Padding(0, 1),
		Cell:     lipgloss.NewStyle().Padding(0, 1),
		Selected: lipgloss.NewStyle().Bold(true).Foreground(cInk).Background(cAccent),
	}))
	in := textinput.New()
	in.Prompt = ""
	in.EchoCharacter = '*'
	in.Cursor.SetMode(cursor.CursorStatic)
	in.TextStyle = lipgloss.NewStyle().Foreground(cText)
	sp := spinner.New(spinner.WithSpinner(spinner.Line), spinner.WithStyle(lipgloss.NewStyle().Foreground(cAccent)))
	h := help.New()
	h.ShortSeparator = "  "
	h.Styles.ShortKey = lipgloss.NewStyle().Bold(true).Foreground(cAccent)
	h.Styles.ShortDesc = dim
	h.Styles.ShortSeparator = dim
	return Model{d: d, ports: t, input: in, spin: sp, help: h}
}

func (m Model) gather() tea.Cmd { return func() tea.Msg { return snapMsg(m.d.Gather()) } }

func tick() tea.Cmd { return tea.Tick(Refresh, func(time.Time) tea.Msg { return tickMsg{} }) }

// Init reads the first snapshot.
func (m Model) Init() tea.Cmd { return tea.Batch(m.gather(), tick()) }

func (m Model) port() *Port {
	if sel := m.ports.Cursor(); sel >= 0 && sel < len(m.snap.Ports) {
		return &m.snap.Ports[sel]
	}
	return nil
}

// working starts an action: busy, with the spinner turning until it is
// done.
func (m Model) working(note string, act tea.Cmd) (Model, tea.Cmd) {
	m.busy, m.note, m.noteErr = true, note, false
	return m, tea.Batch(act, m.spin.Tick)
}

// Update handles keys and results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
	case snapMsg:
		m.snap, m.loaded = Snapshot(msg), true
		m.layout()
	case tickMsg:
		// Now and then the whole screen anew: whatever the kernel or a
		// service wrote over it is gone (Bubble Tea redraws only lines
		// that changed).
		m.ticks++
		if m.ticks%repaintEvery == 0 {
			return m, tea.Batch(m.gather(), tick(), tea.ClearScreen)
		}
		return m, tea.Batch(m.gather(), tick())
	case spinner.TickMsg:
		if !m.busy && m.blinking == "" {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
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
		m.mode, m.password, m.note = modeShowPassword, msg.pw, ""
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

// prompt switches to typing: the input empty or with a value, its
// characters shown or masked.
func (m *Model) prompt(md mode, value string, secret bool) {
	m.mode = md
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.EchoMode = textinput.EchoNormal
	m.input.CharLimit = 128
	if secret {
		m.input.EchoMode = textinput.EchoPassword
	}
	if md == modeAddress {
		m.input.CharLimit = 18
	}
	m.input.Focus()
}

func (m *Model) endPrompt() {
	m.mode = modeNormal
	m.input.SetValue("")
	m.input.Blur()
}

// typed feeds a key to the input: allowed characters only (a space too,
// where it may be), the editing keys as the input has them.
func (m *Model) typed(k tea.KeyMsg, allow func(rune) bool) {
	var rs []rune
	switch k.Type {
	case tea.KeyRunes:
		rs = k.Runes
	case tea.KeySpace:
		rs = []rune{' '}
	default:
		m.input, _ = m.input.Update(k)
		return
	}
	v := []rune(m.input.Value())
	for _, r := range rs {
		if allow(r) && len(v) < m.input.CharLimit {
			v = append(v, r)
		}
	}
	m.input.SetValue(string(v))
	m.input.CursorEnd()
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
			m.mode = modeNormal
			return m.working("Setting a new password for "+AdminUser+" ...",
				func() tea.Msg { pw, err := m.d.Password(); return passwordMsg{pw, err} })
		default:
			m.mode, m.note = modeNormal, ""
		}
		return m, nil
	case modeHostName, modeHostPass, modeHostPass2:
		return m.hostKey(k)
	case modeAddress:
		switch k.Type {
		case tea.KeyEsc:
			m.endPrompt()
		case tea.KeyEnter:
			p := m.port()
			in := m.input.Value()
			m.endPrompt()
			if p == nil || p.Iface == nil {
				return m, nil
			}
			f := p.Iface
			return m.working("Applying "+in+" to "+p.Device+" ...", func() tea.Msg {
				err := m.d.Address(f, in)
				return doneMsg{fmt.Sprintf("%s has the address %s.", f.Device, in), err}
			})
		default:
			m.typed(k, func(r rune) bool { return strings.ContainsRune("0123456789./", r) })
		}
		return m, nil
	}
	switch k.String() {
	case "up", "k":
		m.ports.MoveUp(1)
	case "down", "j":
		m.ports.MoveDown(1)
	case "home":
		m.ports.GotoTop()
	case "end":
		m.ports.GotoBottom()
	case "b":
		if p := m.port(); p != nil && m.blinking == "" {
			dev := p.Device
			m.blinking, m.note, m.noteErr = dev, "", false
			return m, tea.Batch(func() tea.Msg {
				err := m.d.Identify(dev, BlinkSeconds)
				return doneMsg{dev + " blinked.", err}
			}, m.spin.Tick)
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
			m.note = ""
			m.prompt(modeAddress, p.Iface.Addresses[0], false)
		}
	case "h":
		m.hostName, m.hostPass, m.note = "", "", ""
		m.prompt(modeHostName, "", false)
	case "r", "ctrl+l":
		return m, tea.Batch(m.gather(), tea.ClearScreen)
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

// hostKey takes the keys while a break-glass account is being made: its
// name, then its password twice, never shown.
func (m Model) hostKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyEsc:
		m.hostName, m.hostPass = "", ""
		m.endPrompt()
		return m, nil
	case tea.KeyEnter:
	default:
		named := m.mode == modeHostName
		m.typed(k, func(r rune) bool { return !named || r != ' ' }) // no spaces in a user name
		return m, nil
	}
	in := m.input.Value()
	switch m.mode {
	case modeHostName:
		if err := ParseHostUser(in); err != nil {
			m.note, m.noteErr = err.Error(), true
			return m, nil
		}
		m.hostName, m.note = in, ""
		m.prompt(modeHostPass, "", true)
	case modeHostPass:
		if len([]rune(in)) < MinHostPassword {
			m.note, m.noteErr = fmt.Sprintf("The password has at least %d characters.", MinHostPassword), true
			m.input.SetValue("")
			return m, nil
		}
		m.hostPass, m.note = in, ""
		m.prompt(modeHostPass2, "", true)
	case modeHostPass2:
		if in != m.hostPass {
			m.note, m.noteErr = "The two passwords differ; type it again.", true
			m.hostPass = ""
			m.prompt(modeHostPass, "", true)
			return m, nil
		}
		name, pw := m.hostName, m.hostPass
		m.hostName, m.hostPass = "", ""
		m.endPrompt()
		return m.working("Making the host account "+name+" ...", func() tea.Msg {
			err := m.d.HostAccount(name, pw)
			return doneMsg{fmt.Sprintf("%s is a break-glass account: it signs in to the Web UI and over SSH from the LAN.", name), err}
		})
	}
	return m, nil
}

// screenWidth is the width the screen draws in: the terminal's whole
// width, 80 until it is known.
func (m Model) screenWidth() int {
	w := m.width
	if w <= 0 {
		w = 80
	}
	return max(w, 60)
}

// layout sizes the port table to the ports and the screen: the columns
// as wide as their widest value, the MAC address only where it fits.
func (m *Model) layout() {
	type col struct {
		title string
		w     int
	}
	cols := []col{{"PORT", 4}, {"LINK", 4}, {"SPEED", 5}, {"ZONE", 4}, {"ADDRESS", 7}, {"MAC", 17}}
	rows := make([]table.Row, 0, len(m.snap.Ports))
	for _, p := range m.snap.Ports {
		r := table.Row{p.Device, p.Link, speedText(p.SpeedMbps), orDash(p.Zone), m.addrText(p), p.MAC}
		for i, v := range r {
			cols[i].w = max(cols[i].w, lipgloss.Width(v))
		}
		rows = append(rows, r)
	}
	avail := m.screenWidth() - 4 // the panel's borders and padding
	total := 0
	for _, c := range cols {
		total += c.w + 2
	}
	if total > avail {
		cols = cols[:len(cols)-1] // without the MAC address
		for i := range rows {
			rows[i] = rows[i][:len(cols)]
		}
	}
	tc := make([]table.Column, len(cols))
	for i, c := range cols {
		tc[i] = table.Column{Title: c.title, Width: c.w}
	}
	sel := m.ports.Cursor()
	// Rows first when there are fewer columns, columns first when more:
	// the table renders on every change and needs a cell for each column.
	if len(tc) < len(m.ports.Columns()) {
		m.ports.SetRows(rows)
		m.ports.SetColumns(tc)
	} else {
		m.ports.SetColumns(tc)
		m.ports.SetRows(rows)
	}
	m.ports.SetHeight(max(len(rows), 1) + 1)
	m.ports.SetCursor(min(max(sel, 0), max(len(rows)-1, 0)))
}

func (m Model) addrText(p Port) string {
	addr := strings.Join(p.Addrs, " ")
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
		addr += " [admin]"
	}
	if p.Device == m.blinking {
		addr += " << blinking"
	}
	return addr
}

func speedText(mbps int) string {
	switch {
	case mbps <= 0:
		return "-"
	case mbps >= 1000 && mbps%1000 == 0:
		return fmt.Sprintf("%d Gb/s", mbps/1000)
	default:
		return fmt.Sprintf("%d Mb/s", mbps)
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// panel draws a box with its title in the top border, width w in all,
// in single lines (code page 437 has them).
func panel(title string, color lipgloss.Color, w int, lines ...string) string {
	border := lipgloss.NewStyle().Foreground(color)
	inner := w - 4
	var b strings.Builder
	t := head.Foreground(color).Render(title)
	fill := max(inner-1-lipgloss.Width(title), 0)
	b.WriteString(border.Render("┌─ ") + t + border.Render(" "+strings.Repeat("─", fill)+"┐") + "\n")
	for _, l := range lines {
		for _, wl := range strings.Split(lipgloss.NewStyle().Width(inner).Render(l), "\n") {
			pad := max(inner-lipgloss.Width(wl), 0)
			b.WriteString(border.Render("│") + " " + wl + strings.Repeat(" ", pad) + " " + border.Render("│") + "\n")
		}
	}
	b.WriteString(border.Render("└" + strings.Repeat("─", w-2) + "┘"))
	return b.String()
}

// View draws the screen.
func (m Model) View() string {
	w := m.screenWidth()
	host := m.snap.Host
	if host == "" {
		host = "testudo"
	}
	left := titleBar.Render("Testudo " + m.d.Version)
	right := hostTag.Render(host)
	gap := max(w-lipgloss.Width(left)-lipgloss.Width(right), 1)
	top := left + dim.Render(strings.Repeat("─", gap)) + right
	// "Testudo <version>" for those who look for it in words.
	top = strings.Replace(top, "TESTUDO "+m.d.Version, "Testudo "+m.d.Version, 1)

	if !m.loaded {
		return top + "\n\n  " + m.spin.View() + " Reading the ports ...\n"
	}
	if m.mode == modeShowPassword {
		return top + "\n\n" + panel("New password", cWarn, w,
			"user      "+head.Render(AdminUser),
			"password  "+loud.Render(m.password),
			"",
			"Write it down now: it is shown once. Any key hides it.") + "\n"
	}

	var out []string
	out = append(out, top)

	// The Web UI and the setup code, side by side when both are there.
	var web []string
	if len(m.snap.Console) > 0 {
		for _, u := range m.snap.Console {
			web = append(web, link.Render(u))
		}
	} else {
		web = append(web, dim.Render("no address yet on a port it is reachable from"))
	}
	if err := m.snap.Daemon; err != nil {
		why := err.Error()
		switch st := m.snap.DaemonState; {
		case m.snap.StateMount != "" && m.snap.StateMount != "active" && st != "active":
			why = "its state partition is not mounted (" + m.snap.StateMount + "); a disk under 17 GB has no room for it: lsblk"
		case st == "failed":
			why = "testudo.service failed"
		case st == "activating" || st == "reloading":
			why = "testudo.service is starting"
		case st != "" && st != "active":
			why = "testudo.service is " + st
		case strings.Contains(why, "is not running here"):
			why = "no control socket yet; it is still starting"
		}
		web = append(web, bad.Render("Testudo is not answering: "+why),
			dim.Render("Why: Alt+F2, sign in as root, journalctl -u testudo -b"))
	}
	if m.snap.SetupCode != "" {
		lw := w / 2
		code := []string{loud.Render(m.snap.SetupCode), dim.Render("Open the Web UI and type it to make the first administrator.")}
		l := panel("Web UI", cAccent, lw, web...)
		r := panel("Setup code", cWarn, w-lw, code...)
		// The same height, side by side.
		for lipgloss.Height(l) < lipgloss.Height(r) {
			web = append(web, "")
			l = panel("Web UI", cAccent, lw, web...)
		}
		for lipgloss.Height(r) < lipgloss.Height(l) {
			code = append(code, "")
			r = panel("Setup code", cWarn, w-lw, code...)
		}
		out = append(out, lipgloss.JoinHorizontal(lipgloss.Top, l, r))
	} else {
		out = append(out, panel("Web UI", cAccent, w, web...))
	}

	// The uplinks: what each got, from which router, and a clash.
	for _, u := range m.snap.Uplinks {
		color := cAccent
		got := dim.Render("waiting for an address by DHCP")
		if u.Addr != "" {
			got = head.Render(u.Addr)
			if u.Gateway != "" {
				got += " from " + u.Gateway
				if u.Router != "" {
					got += " (" + good.Render(u.Router) + ")"
				}
			}
		}
		lines := []string{head.Render(u.Device) + "  " + got}
		if u.Clash != "" {
			color = cBad
			fix := "give the other port another network"
			if dev, net, ok := strings.Cut(u.Suggest, " "); ok {
				fix = "give " + dev + " another network, such as " + net + " (choose it, key a)"
			}
			lines = append(lines, bad.Render(u.Clash+": nothing gets through."), warn.Render(fix))
		}
		out = append(out, panel("Uplink", color, w, lines...))
	}

	// The ports.
	if len(m.snap.Ports) == 0 {
		out = append(out, panel("Ports", cAccent, w, dim.Render("no Ethernet ports found")))
	} else {
		out = append(out, panel("Ports", cAccent, w, strings.Split(m.ports.View(), "\n")...))
	}

	bottom := len(out)
	// Break-glass, then the line of the moment: a question, an input, the
	// last outcome, then the keys.
	if len(m.snap.BreakGlass) > 0 {
		out = append(out, " "+head.Render("Break-glass")+"  "+good.Render(strings.Join(m.snap.BreakGlass, ", ")))
	} else {
		out = append(out, " "+head.Render("Break-glass")+"  "+warn.Render("no host account yet: press h to make one, the way in when the Web UI's users fail"))
	}
	note := func() string {
		switch {
		case m.note == "":
			return ""
		case m.noteErr:
			return " " + bad.Render("x "+m.note)
		default:
			return " " + good.Render("√") + " " + m.note
		}
	}
	switch m.mode {
	case modeConfirmPassword:
		out = append(out, " "+warn.Render(fmt.Sprintf("Give %s a new random password? The old one stops working.", AdminUser))+"  "+dim.Render("[y / any other key]"))
	case modeAddress:
		out = append(out, fmt.Sprintf(" New address for %s: %s", head.Render(m.port().Device), m.input.View()),
			" "+dim.Render("Enter applies (DHCP on the port moves along), Esc cancels."))
	case modeHostName, modeHostPass, modeHostPass2:
		if n := note(); n != "" {
			out = append(out, n)
		}
		var q string
		switch m.mode {
		case modeHostName:
			q = fmt.Sprintf("Break-glass account, a host user in %s.  Name:", AdminGroup)
		case modeHostPass:
			q = fmt.Sprintf("Password for %s (%d characters or more):", m.hostName, MinHostPassword)
		default:
			q = fmt.Sprintf("The password for %s again:", m.hostName)
		}
		out = append(out, " "+q+" "+m.input.View(),
			" "+dim.Render("Enter goes on, Esc cancels. It signs in to the Web UI and over SSH from the LAN when the Web UI's own users fail."))
	default:
		switch {
		case m.busy:
			out = append(out, " "+m.spin.View()+" "+m.note)
		case m.blinking != "":
			out = append(out, " "+m.spin.View()+" "+m.blinking+" is blinking: look for its LEDs.")
		default:
			if n := note(); n != "" {
				out = append(out, n)
			}
		}
		out = append(out, " "+m.help.View(keys_))
	}
	// Lines longer than the screen wrap, indented, rather than run off.
	wrap := lipgloss.NewStyle().Width(w - 1)
	rows := 0
	for i, l := range out {
		if lipgloss.Width(l) > w {
			out[i] = strings.ReplaceAll(wrap.Render(l), "\n", "\n ")
		}
		rows += lipgloss.Height(out[i])
	}
	// The whole screen: the keys and the prompts at its foot.
	if pad := m.height - rows - 1; pad > 0 {
		out = append(out[:bottom], append(make([]string, pad), out[bottom:]...)...)
	}
	return strings.Join(out, "\n") + "\n"
}

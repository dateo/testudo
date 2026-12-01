package main

import (
	"flag"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/noahzmr/testudo/internal/config"
	"github.com/noahzmr/testudo/internal/engine"
	"github.com/noahzmr/testudo/internal/setupconsole"
)

// cmdConsole runs the setup console (internal/setupconsole): the screen
// an appliance shows on tty1 (packaging/appliance). Root only: it acts
// over the daemon's control socket as the host's administrator and blinks
// ports through the kernel.
func cmdConsole(args []string) error {
	cfg := config.Default()
	fs := flag.NewFlagSet("console", flag.ExitOnError)
	storage := fs.String("storage", cfg.StorageDir, "storage directory of the running daemon")
	port := fs.Int("port", 8443, "the Web UI's port, for the addresses the screen shows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Dialled on every call: the daemon may start after the console, or
	// restart while it runs.
	call := func(method, path string, body any, ifMatch int64, out any) error {
		c, err := dialControl(*storage)
		if err != nil {
			return err
		}
		return c.call(method, path, body, ifMatch, out)
	}
	accounts := setupconsole.HostAccounts{GroupFile: "/etc/group"}
	src := setupconsole.Source{Call: call, SysNet: "/sys/class/net", WebPort: *port, Accounts: accounts,
		// While the daemon does not answer, the screen says what its unit
		// is doing (systemctl is-active prints the state, exit code aside).
		Unit: func() string {
			out, _ := exec.Command("systemctl", "is-active", "testudo.service").Output()
			return strings.TrimSpace(string(out))
		}}
	version := engine.Version
	if version == "" {
		version = "dev"
	}
	m := setupconsole.New(setupconsole.Deps{
		Version:  version,
		Gather:   src.Gather,
		Identify: setupconsole.Identify,
		Password: func() (string, error) { return setupconsole.SetAdminPassword(call) },
		Address: func(f *setupconsole.Iface, next string) error {
			p, err := setupconsole.ParseLANAddress(next)
			if err != nil {
				return err
			}
			return setupconsole.SetAddress(call, f, p)
		},
		HostAccount: accounts.Create,
	})
	// The Linux console has 16 colours, the screen's palette: no
	// 256-colour codes, whatever TERM says. Its background is dark; asking
	// the terminal would only wait on one that never answers.
	lipgloss.SetColorProfile(termenv.ANSI)
	lipgloss.SetHasDarkBackground(true)
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

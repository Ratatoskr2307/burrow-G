package launch

import (
	"path/filepath"
	"strings"
)

// wezterm opens a new tab in the WezTerm window burrow-G runs in.
type wezterm struct {
	exe    string
	output func(name string, args ...string) (string, error)
}

// detectWezTerm matches a WezTerm pane. wezterm cli finds the window through
// WEZTERM_PANE and talks to WezTerm over its socket, not this terminal.
func detectWezTerm(getenv func(string) string) (Terminal, bool) {
	if getenv("WEZTERM_PANE") == "" {
		return nil, false
	}
	exe := "wezterm"
	if dir := getenv("WEZTERM_EXECUTABLE_DIR"); dir != "" {
		exe = filepath.Join(dir, "wezterm")
	}
	return wezterm{exe: exe, output: output}, true
}

func (wezterm) Name() string { return "wezterm" }

// OpenTab spawns the tab, then titles it: spawn has no title option.
func (w wezterm) OpenTab(dir, title string, argv []string) error {
	pane, err := w.output(w.exe, wezSpawnArgs(dir, argv)...)
	if err != nil {
		return err
	}
	// WezTerm before 20230408 has no set-tab-title; the tab is open, so keep going.
	_, _ = w.output(w.exe, wezTitleArgs(strings.TrimSpace(pane), title)...)
	return nil
}

func wezSpawnArgs(dir string, argv []string) []string {
	return append([]string{"cli", "spawn", "--cwd", dir, "--"}, argv...)
}

func wezTitleArgs(pane, title string) []string {
	return []string{"cli", "set-tab-title", "--pane-id", pane, "--", title}
}

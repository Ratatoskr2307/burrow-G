package launch

import "testing"

const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// name is the detected terminal's name, "" for nil.
func name(term Terminal) string {
	if term == nil {
		return ""
	}
	return term.Name()
}

// call is one program run by a fake run, start or output.
type call struct {
	name string
	args []string
}

// Which terminal wins when several match. Each terminal's own variables are
// tested next to it (tmux_test.go, wezterm_test.go, …).
func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string // "" means nil
	}{
		{"unknown terminal", map[string]string{}, ""},
		{"GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		// GoLand started from GNOME inherits its variables, but tabs would open in GNOME, not GoLand.
		{"GoLand's terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "TERMINAL_EMULATOR": jetbrains}, ""},
		{"tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color"}, "tmux"},
		{"tmux inside GNOME Terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "tmux"},
		// A tmux window opens inside tmux, whichever terminal tmux runs in.
		{"tmux inside GoLand's terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "TERMINAL_EMULATOR": jetbrains}, "tmux"},
		// A program started from tmux inherits TMUX but sets its own TERM: the window would open in a hidden tmux.
		{"GoLand started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "TERMINAL_EMULATOR": jetbrains}, ""},
		{"GNOME Terminal started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		{"kitty", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty"}, "kitty"},
		{"WezTerm", map[string]string{"WEZTERM_PANE": "0"}, "wezterm"},
		{"Konsole", map[string]string{"KONSOLE_DBUS_SESSION": "/Sessions/1"}, "konsole"},
		// A terminal started from GNOME Terminal inherits its variables; GNOME goes last.
		{"kitty started from GNOME Terminal", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "kitty"},
		// Konsole and WezTerm keep the kitty variables they inherit, but set their own TERM.
		{"Konsole started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-256color", "KONSOLE_DBUS_SESSION": "/Sessions/1"}, "konsole"},
		{"WezTerm started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-256color", "WEZTERM_PANE": "0"}, "wezterm"},
		// WezTerm and Konsole both use TERM=xterm-256color: nothing tells this case
		// apart, and WezTerm wins (a known limit, in the README).
		{"Konsole started from WezTerm", map[string]string{"WEZTERM_PANE": "0", "KONSOLE_DBUS_SESSION": "/Sessions/1"}, "wezterm"},
		{"WezTerm started from GNOME Terminal", map[string]string{"WEZTERM_PANE": "0", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "wezterm"},
		{"Konsole started from GNOME Terminal", map[string]string{"KONSOLE_DBUS_SESSION": "/Sessions/1", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "konsole"},
		{"tmux inside kitty", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "KITTY_WINDOW_ID": "1"}, "tmux"},
		{"GoLand started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "TERMINAL_EMULATOR": jetbrains}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := name(Detect(env(tt.vars))); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

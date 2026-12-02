package launch

import "errors"

// errKittyRemoteOff says how to let burrow-G open kitty tabs.
var errKittyRemoteOff = errors.New(`kitty: new tabs need remote control: add "allow_remote_control socket-only" and "listen_on unix:@kitty" to kitty.conf, then restart kitty`)

// kitty opens a new tab in the kitty window burrow-G runs in, through kitty's
// remote control socket.
type kitty struct {
	socket string // KITTY_LISTEN_ON, "" when remote control is off
	window string // KITTY_WINDOW_ID
	run    func(name string, args ...string) error
}

// detectKitty matches a kitty window. Without a socket it still matches, so
// enter explains what to turn on instead of resuming in place.
func detectKitty(getenv func(string) string) (Terminal, bool) {
	window := getenv("KITTY_WINDOW_ID")
	if window == "" {
		return nil, false
	}
	return kitty{socket: getenv("KITTY_LISTEN_ON"), window: window, run: run}, true
}

func (kitty) Name() string { return "kitty" }

func (k kitty) OpenTab(dir, title string, argv []string) error {
	// Without a socket kitty @ talks through this terminal, and the TUI reading
	// the same terminal would swallow kitty's answer.
	if k.socket == "" {
		return errKittyRemoteOff
	}
	return k.run("kitty", kittyArgs(k.socket, k.window, dir, title, argv)...)
}

func kittyArgs(socket, window, dir, title string, argv []string) []string {
	args := []string{
		"@", "--to", socket, "launch", "--type=tab",
		// The tab joins burrow-G's OS window, not whichever window is active.
		"--next-to=id:" + window,
		"--cwd=" + dir, "--tab-title=" + title, "--",
	}
	return append(args, argv...)
}

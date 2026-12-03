package launch

import "strings"

// konsole opens a new tab in Konsole. The tab goes to a window of the running
// Konsole only with "Run all Konsole windows in a single process" on (off by
// default); otherwise Konsole opens a new window.
type konsole struct {
	start func(name string, args ...string) error
}

// detectKonsole matches a Konsole session, which gets KONSOLE_DBUS_SESSION.
func detectKonsole(getenv func(string) string) (Terminal, bool) {
	if getenv("KONSOLE_DBUS_SESSION") != "" {
		return konsole{start: start}, true
	}
	return nil, false
}

func (konsole) Name() string { return "konsole" }

// OpenTab starts konsole without waiting: when it can't hand the tab to the
// running Konsole it becomes that new window, and must keep running.
func (k konsole) OpenTab(dir, title string, argv []string) error {
	return k.start("konsole", konsoleArgs(dir, title, argv)...)
}

// konsoleTitle keeps a title literal. Konsole expands %d, %n, … in it with no
// escape, and -p ends its value at ;.
var konsoleTitle = strings.NewReplacer("%", "%⁠", ";", "；")

func konsoleArgs(dir, title string, argv []string) []string {
	// -e takes every argument after it as the command, so it goes last.
	args := []string{"--new-tab", "--workdir", dir, "-p", "tabtitle=" + konsoleTitle.Replace(title), "-e"}
	return append(args, argv...)
}

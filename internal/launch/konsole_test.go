package launch

import (
	"slices"
	"testing"
)

func TestDetectKonsole(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"KONSOLE_DBUS_SESSION", map[string]string{"KONSOLE_DBUS_SESSION": "/Sessions/1"}, "konsole"},
		{"neither", map[string]string{"TERM": "xterm-256color"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, ok := detectKonsole(env(tt.vars))
			if got := name(term); got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
			}
		})
	}
}

func TestKonsoleArgs(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string // the -p value
	}{
		{"plain", "Fix auth", "tabtitle=Fix auth"},
		// Konsole expands %d, %n, … in a tab title and has no escape; a word joiner
		// after % hides the code without showing anything.
		{"percent codes", "100% done %d", "tabtitle=100%⁠ done %⁠d"},
		// -p reads ; as the end of the value; a full-width ; keeps the rest of the title.
		{"semicolon", "fix a; b", "tabtitle=fix a； b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := konsoleArgs("/home/u/my proj", tt.title, []string{"claude", "--resume", "abc"})
			want := []string{"--new-tab", "--workdir", "/home/u/my proj", "-p", tt.want, "-e", "claude", "--resume", "abc"}
			if !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

func TestKonsoleOpenTab_RunsKonsole(t *testing.T) {
	var got call
	k := konsole{start: func(name string, args ...string) error {
		got = call{name, args}
		return nil
	}}
	argv := []string{"codex", "resume", "x"}
	if err := k.OpenTab("/tmp", "T", argv); err != nil {
		t.Fatal(err)
	}
	if got.name != "konsole" || !slices.Equal(got.args, konsoleArgs("/tmp", "T", argv)) {
		t.Errorf("ran %q %q", got.name, got.args)
	}
}

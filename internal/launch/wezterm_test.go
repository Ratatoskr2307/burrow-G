package launch

import (
	"errors"
	"slices"
	"testing"
)

func TestDetectWezTerm(t *testing.T) {
	tests := []struct {
		name    string
		vars    map[string]string
		want    string
		wantExe string
	}{
		{"WEZTERM_PANE", map[string]string{"WEZTERM_PANE": "3"}, "wezterm", "wezterm"},
		// WezTerm puts its folder in WEZTERM_EXECUTABLE_DIR; it may not be on PATH (AppImage, macOS app).
		{"executable folder", map[string]string{"WEZTERM_PANE": "3", "WEZTERM_EXECUTABLE_DIR": "/opt/wez"}, "wezterm", "/opt/wez/wezterm"},
		{"no pane", map[string]string{"WEZTERM_EXECUTABLE_DIR": "/opt/wez"}, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, ok := detectWezTerm(env(tt.vars))
			if got := name(term); got != tt.want || ok != (tt.want != "") {
				t.Fatalf("got %q, %v; want %q", got, ok, tt.want)
			}
			if w, isWez := term.(wezterm); isWez && w.exe != tt.wantExe {
				t.Errorf("exe %q, want %q", w.exe, tt.wantExe)
			}
		})
	}
}

func TestWezTermArgs(t *testing.T) {
	spawn := wezSpawnArgs("/home/u/my proj", []string{"claude", "--resume", "abc"})
	if want := []string{"cli", "spawn", "--cwd", "/home/u/my proj", "--", "claude", "--resume", "abc"}; !slices.Equal(spawn, want) {
		t.Errorf("spawn: got  %q\nwant %q", spawn, want)
	}
	// -- keeps a title starting with - from being read as an option.
	title := wezTitleArgs("17", "-Fix auth")
	if want := []string{"cli", "set-tab-title", "--pane-id", "17", "--", "-Fix auth"}; !slices.Equal(title, want) {
		t.Errorf("title: got  %q\nwant %q", title, want)
	}
}

// call is one program run by a fake output.
type call struct {
	name string
	args []string
}

func TestWezTermOpenTab(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	tests := []struct {
		name    string
		spawn   error // error from cli spawn
		title   error // error from cli set-tab-title
		wantErr string
		want    []call
	}{
		{
			"spawns, then titles the new pane", nil, nil, "",
			[]call{{"wezterm", wezSpawnArgs("/tmp", argv)}, {"wezterm", wezTitleArgs("17", "T")}},
		},
		{
			"spawn fails", errors.New("wezterm: failed to connect to GUI"), nil, "wezterm: failed to connect to GUI",
			[]call{{"wezterm", wezSpawnArgs("/tmp", argv)}},
		},
		{
			// WezTerm before 20230408 has no set-tab-title; the tab is open, so that is no error.
			"title fails", nil, errors.New("wezterm: unrecognized subcommand"), "",
			[]call{{"wezterm", wezSpawnArgs("/tmp", argv)}, {"wezterm", wezTitleArgs("17", "T")}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []call
			w := wezterm{exe: "wezterm", output: func(name string, args ...string) (string, error) {
				got = append(got, call{name, args})
				if args[1] == "spawn" {
					return "17\n", tt.spawn
				}
				return "", tt.title
			}}
			err := w.OpenTab("/tmp", "T", argv)
			if (err == nil && tt.wantErr != "") || (err != nil && err.Error() != tt.wantErr) {
				t.Errorf("err %v, want %q", err, tt.wantErr)
			}
			if !slices.EqualFunc(got, tt.want, func(a, b call) bool { return a.name == b.name && slices.Equal(a.args, b.args) }) {
				t.Errorf("ran %q\nwant %q", got, tt.want)
			}
		})
	}
}

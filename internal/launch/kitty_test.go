package launch

import (
	"slices"
	"testing"
)

const kittySocket = "unix:@kitty-1234"

func TestDetectKitty(t *testing.T) {
	tests := []struct {
		name       string
		vars       map[string]string
		want       string
		wantSocket string
	}{
		{"remote control on", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-kitty"}, "kitty", kittySocket},
		// Still kitty: enter must say how to turn remote control on, not resume in place.
		{"remote control off", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty"}, "kitty", ""},
		{"no window", map[string]string{"KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-kitty"}, "", ""},
		// A terminal started from kitty keeps KITTY_WINDOW_ID but sets its own TERM.
		{"inherited KITTY_WINDOW_ID", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-256color"}, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, ok := detectKitty(env(tt.vars))
			if got := name(term); got != tt.want || ok != (tt.want != "") {
				t.Fatalf("got %q, %v; want %q", got, ok, tt.want)
			}
			if k, isKitty := term.(kitty); isKitty && k.socket != tt.wantSocket {
				t.Errorf("socket %q, want %q", k.socket, tt.wantSocket)
			}
		})
	}
}

func TestKittyArgs(t *testing.T) {
	got := kittyArgs(kittySocket, "7", "/home/u/my proj", "-Fix auth", []string{"claude", "--resume", "abc"})
	want := []string{
		"@", "--to", kittySocket, "launch", "--type=tab", "--next-to=id:7",
		"--cwd=/home/u/my proj", "--tab-title=-Fix auth", "--", "claude", "--resume", "abc",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestKittyOpenTab(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	t.Run("runs kitty over the socket", func(t *testing.T) {
		var got call
		k := kitty{socket: kittySocket, window: "7", run: func(name string, args ...string) error {
			got = call{name, args}
			return nil
		}}
		if err := k.OpenTab("/tmp", "T", argv); err != nil {
			t.Fatal(err)
		}
		if got.name != "kitty" || !slices.Equal(got.args, kittyArgs(kittySocket, "7", "/tmp", "T", argv)) {
			t.Errorf("ran %q %q", got.name, got.args)
		}
	})
	// Without a socket kitty @ would talk through this terminal and race the TUI for its input.
	t.Run("no socket", func(t *testing.T) {
		k := kitty{window: "7", run: func(name string, args ...string) error {
			t.Errorf("ran %q %q without a socket", name, args)
			return nil
		}}
		if err := k.OpenTab("/tmp", "T", argv); err != errKittyRemoteOff {
			t.Errorf("got %v, want errKittyRemoteOff", err)
		}
	})
}

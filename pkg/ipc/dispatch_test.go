package ipc

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	luaStatus     = `{"configProvider": "lua", "backend": "drm"}`
	classicStatus = `{"configProvider": "hyprlang", "backend": "drm"}`
	oldStatus     = "unknown request"
)

// fakeHyprland answers requests like the Hyprland socket and returns
// a function that lists the received dispatch commands
func fakeHyprland(t *testing.T, replies map[string]string) func() []string {
	t.Helper()

	// t.TempDir() can be too long for a unix socket path
	dir, err := os.MkdirTemp("", "hd")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	if err := os.MkdirAll(filepath.Join(dir, "hypr", "test"), 0o755); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("unix", getUnixSockAdress())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	var mu sync.Mutex
	var dispatches []string

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			buffer := make([]byte, 4096)
			n, _ := conn.Read(buffer)
			request := string(buffer[:n])

			reply, known := replies[request]
			if strings.HasPrefix(request, "dispatch ") {
				mu.Lock()
				dispatches = append(dispatches, request)
				mu.Unlock()
				if !known {
					reply = "ok"
				}
			}

			conn.Write([]byte(reply))
			conn.Close()
		}
	}()

	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(dispatches)
	}
}

func TestDispatchSyntax(t *testing.T) {
	classicFocus := "dispatch focuswindow address:0xabc"
	classicRaise := "dispatch alterzorder top,address:0xabc"
	classicClose := "dispatch closewindow address:0xabc"

	tests := []struct {
		name, status, focus, raise, close string
	}{
		{"lua", luaStatus,
			`dispatch hl.dsp.focus({ window = "address:0xabc" })`,
			`dispatch hl.dsp.window.alter_zorder({ mode = "top", window = "address:0xabc" })`,
			`dispatch hl.dsp.window.close({ window = "address:0xabc" })`},
		{"hyprlang", classicStatus, classicFocus, classicRaise, classicClose},
		{"version without status", oldStatus, classicFocus, classicRaise, classicClose},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dispatches := fakeHyprland(t, map[string]string{"j/status": test.status})

			if err := ActivateWindow(Client{Address: "0xabc"}); err != nil {
				t.Fatal(err)
			}
			if err := CloseWindow("0xabc"); err != nil {
				t.Fatal(err)
			}

			want := []string{test.focus, test.raise, test.close}
			if got := dispatches(); !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDispatchErrorReply(t *testing.T) {
	fakeHyprland(t, map[string]string{
		"j/status":                           classicStatus,
		"dispatch focuswindow address:0xabc": "No such window found",
	})

	err := ActivateWindow(Client{Address: "0xabc"})
	if err == nil || !strings.Contains(err.Error(), "No such window found") {
		t.Errorf("error reply not reported: %v", err)
	}
}

func TestActivateMinimizedWindow(t *testing.T) {
	numbered := `[{"focused": false, "activeWorkspace": {"id": 1, "name": "1"}},
		{"focused": true, "activeWorkspace": {"id": 2, "name": "2"}}]`
	named := `[{"focused": true, "activeWorkspace": {"id": -1337, "name": "web"}}]`
	namedNoId := `[{"focused": true, "activeWorkspace": {"address": "web", "type": "normal", "name": "web"}}]`

	tests := []struct {
		name, status, monitors string
		want                   []string
	}{
		{"lua", luaStatus, numbered, []string{
			`dispatch hl.dsp.window.move({ workspace = "2", follow = false, window = "address:0xabc" })`,
			`dispatch hl.dsp.focus({ window = "address:0xabc" })`,
			`dispatch hl.dsp.window.alter_zorder({ mode = "top", window = "address:0xabc" })`,
		}},
		{"hyprlang", classicStatus, numbered, []string{
			"dispatch movetoworkspacesilent 2,address:0xabc",
			"dispatch focuswindow address:0xabc",
			"dispatch alterzorder top,address:0xabc",
		}},
		{"named workspace without id", luaStatus, namedNoId, []string{
			`dispatch hl.dsp.window.move({ workspace = "name:web", follow = false, window = "address:0xabc" })`,
			`dispatch hl.dsp.focus({ window = "address:0xabc" })`,
			`dispatch hl.dsp.window.alter_zorder({ mode = "top", window = "address:0xabc" })`,
		}},
		{"named workspace", classicStatus, named, []string{
			"dispatch movetoworkspacesilent name:web,address:0xabc",
			"dispatch focuswindow address:0xabc",
			"dispatch alterzorder top,address:0xabc",
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dispatches := fakeHyprland(t, map[string]string{
				"j/status":   test.status,
				"j/monitors": test.monitors,
			})

			client := Client{Address: "0xabc"}
			client.Workspace.Name = MinimizedWorkspace
			if err := ActivateWindow(client); err != nil {
				t.Fatal(err)
			}
			if got := dispatches(); !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestFailedRestoreDoesNotFocus(t *testing.T) {
	dispatches := fakeHyprland(t, map[string]string{
		"j/status":   classicStatus,
		"j/monitors": `[{"focused": true, "activeWorkspace": {"id": 2, "name": "2"}}]`,
		"dispatch movetoworkspacesilent 2,address:0xabc": "Window not found",
	})

	client := Client{Address: "0xabc"}
	client.Workspace.Name = MinimizedWorkspace
	if err := ActivateWindow(client); err == nil {
		t.Error("error reply not reported")
	}
	// Focus would open the special workspace
	if got := dispatches(); len(got) != 1 {
		t.Errorf("unexpected dispatches: %q", got)
	}
}

func TestIsMinimized(t *testing.T) {
	for name, want := range map[string]bool{
		"special:minimized": true,
		"special:special":   false,
		"special":           false,
		"minimized":         false,
		"2":                 false,
	} {
		client := Client{}
		client.Workspace.Name = name
		if got := client.IsMinimized(); got != want {
			t.Errorf("%q: got %v, want %v", name, got, want)
		}
	}
}

package badge

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// Runs against a private bus, not the one of the user
func TestListen(t *testing.T) {
	daemon := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	stdout, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := daemon.Start(); err != nil {
		t.Skip("dbus-daemon is not available:", err)
	}
	t.Cleanup(func() {
		daemon.Process.Kill()
		daemon.Wait()
	})

	address, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))

	counts := NewCounts()
	changes := make(chan int64, 100)
	err = Listen(Handler{
		OnUpdate: func(sender string, appID string, properties map[string]dbus.Variant) {
			counts.Update(sender, appID, properties)
			changes <- counts.Get("app")
		},
		OnLeave: func(sender string) {
			if len(counts.RemoveSender(sender)) > 0 {
				changes <- counts.Get("app")
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	app, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	for count := int64(1); count <= 50; count++ {
		err := app.Emit("/", launcherInterface+".Update", "application://app.desktop",
			props(map[string]any{"count": count, "count-visible": true}))
		if err != nil {
			t.Fatal(err)
		}
	}
	app.Close()

	// 50 updates in order, then the app leaves
	for i := int64(1); i <= 51; i++ {
		want := i % 51
		select {
		case got := <-changes:
			if got != want {
				t.Fatalf("change %d: got %d, want %d", i, got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("change %d did not arrive", i)
		}
	}
}

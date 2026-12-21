// Package badge receives the counters apps announce with the Unity launcher API,
// the protocol docks and apps commonly use for unread badges.
// See https://wiki.ubuntu.com/Unity/LauncherAPI
package badge

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

const (
	launcherInterface = "com.canonical.Unity.LauncherEntry"
	launcherName      = "com.canonical.Unity"

	busInterface = "org.freedesktop.DBus"
)

// Handler receives events one by one, in the order they were sent
type Handler struct {
	// OnUpdate is called when an app announces its properties
	OnUpdate func(sender string, appID string, properties map[string]dbus.Variant)
	// OnLeave is called when a client disconnects from the bus
	OnLeave func(sender string)
}

// Listen subscribes to the session bus and handles events in the background
func Listen(handler Handler) error {
	// The default signal handler does not keep the order
	conn, err := dbus.ConnectSessionBus(dbus.WithSignalHandler(dbus.NewSequentialSignalHandler()))
	if err != nil {
		return fmt.Errorf("failed to connect to the session bus: %w", err)
	}

	signals := make(chan *dbus.Signal, 16)
	conn.Signal(signals)

	matches := [][]dbus.MatchOption{
		{dbus.WithMatchInterface(launcherInterface), dbus.WithMatchMember("Update")},
		{dbus.WithMatchSender(busInterface), dbus.WithMatchInterface(busInterface), dbus.WithMatchMember("NameOwnerChanged")},
	}
	for _, match := range matches {
		if err := conn.AddMatchSignal(match...); err != nil {
			conn.Close()
			return fmt.Errorf("failed to subscribe to signals: %w", err)
		}
	}

	go func() {
		for signal := range signals {
			handle(signal, handler)
		}
	}()

	// Apps using libunity announce their counters again when this name appears.
	// Signals arrive without it too, so it is fine if another dock has it
	conn.RequestName(launcherName, dbus.NameFlagAllowReplacement|dbus.NameFlagDoNotQueue)

	return nil
}

func handle(signal *dbus.Signal, handler Handler) {
	switch signal.Name {
	case launcherInterface + ".Update":
		var uri string
		var properties map[string]dbus.Variant
		if dbus.Store(signal.Body, &uri, &properties) != nil {
			return
		}
		if appID, ok := ParseAppURI(uri); ok {
			handler.OnUpdate(signal.Sender, appID, properties)
		}

	case busInterface + ".NameOwnerChanged":
		var name, oldOwner, newOwner string
		if dbus.Store(signal.Body, &name, &oldOwner, &newOwner) != nil {
			return
		}
		// A client has left when its unique name has
		if newOwner == "" && name == oldOwner {
			handler.OnLeave(name)
		}
	}
}

// Package action builds dock buttons that run a command instead of
// representing an application
package action

import (
	"github.com/gotk3/gotk3/gtk"
	"github.com/hashicorp/go-hclog"

	"hypr-dock/internal/desktop"
	"hypr-dock/internal/item"
	"hypr-dock/internal/settings"
)

// NewLauncher returns the app launcher button, or nil when it is not shown
func NewLauncher(settings *settings.Settings, log hclog.Logger) *gtk.Box {
	config := settings.Launcher
	if !config.Enable {
		return nil
	}

	return newButton("launcher", "Apps", config.Icon, LauncherCommand(config.Command), settings, log)
}

// NewTrash returns the trash button, or nil when it is not shown
func NewTrash(settings *settings.Settings, log hclog.Logger) *gtk.Box {
	config := settings.Trash
	if !config.Enable {
		return nil
	}

	return newButton("trash", "Trash", config.Icon, TrashCommand(config.Command), settings, log)
}

func newButton(name, tooltip, icon, command string, settings *settings.Settings, log hclog.Logger) *gtk.Box {
	if command == "" {
		log.Warn("No program found for the button, set its Command in the config", "button", name)
		return nil
	}

	box, button, _, err := item.NewButton(name, icon, tooltip, settings, log)
	if err != nil {
		log.Error("Unable to create button", "button", name, "error", err)
		return nil
	}

	button.Connect("clicked", func() {
		if err := desktop.Launch(command); err != nil {
			log.Error("Unable to run button command", "button", name, "error", err)
		}
	})

	return box
}

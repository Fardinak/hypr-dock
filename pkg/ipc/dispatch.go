package ipc

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/goccy/go-json"
)

// ActivateWindow focuses the window and brings it to the front,
// restoring it first if it is minimized
func ActivateWindow(client Client) error {
	var err error
	if client.IsMinimized() {
		err = restoreWindow(client.Address)
	}
	if err == nil {
		err = focusWindow(client.Address)
	}
	if err == nil {
		err = raiseWindow(client.Address)
	}
	if err != nil {
		log.Printf("Failed to activate window %s: %v", client.Address, err)
	}
	return err
}

// CloseWindow asks the window to close
func CloseWindow(address string) error {
	err := dispatch(
		"closewindow address:"+address,
		fmt.Sprintf("hl.dsp.window.close({ window = %q })", "address:"+address),
	)
	if err != nil {
		log.Printf("Failed to close window %s: %v", address, err)
	}
	return err
}

func focusWindow(address string) error {
	return dispatch(
		"focuswindow address:"+address,
		fmt.Sprintf("hl.dsp.focus({ window = %q })", "address:"+address),
	)
}

// raiseWindow puts a floating window above the others, which focusing doesn't do
func raiseWindow(address string) error {
	return dispatch(
		"alterzorder top,address:"+address,
		fmt.Sprintf("hl.dsp.window.alter_zorder({ mode = \"top\", window = %q })", "address:"+address),
	)
}

// restoreWindow moves the window to the active normal workspace.
// It must come before the focus, which would open the special workspace
func restoreWindow(address string) error {
	monitors, err := GetMonitors()
	if err != nil {
		return err
	}

	for _, monitor := range monitors {
		if !monitor.Focused {
			continue
		}

		// Named workspaces have a negative id, or none since Hyprland 0.57
		workspace := strconv.Itoa(monitor.ActiveWorkspace.Id)
		if monitor.ActiveWorkspace.Id <= 0 {
			workspace = "name:" + monitor.ActiveWorkspace.Name
		}

		return dispatch(
			fmt.Sprintf("movetoworkspacesilent %s,address:%s", workspace, address),
			fmt.Sprintf("hl.dsp.window.move({ workspace = %q, follow = false, window = %q })", workspace, "address:"+address),
		)
	}
	return errors.New("no focused monitor")
}

// dispatch runs a dispatcher in the syntax the running config needs:
// with a Lua config, Hyprland evaluates the argument of "dispatch" as Lua code
func dispatch(classic string, lua string) error {
	isLua, err := isLuaConfig()
	if err != nil {
		return err
	}

	command := classic
	if isLua {
		command = lua
	}

	response, err := Hyprctl("dispatch " + command)
	if err != nil {
		return err
	}

	reply := strings.TrimSpace(string(response))
	if reply != "ok" {
		return fmt.Errorf("dispatch %s: %s", command, reply)
	}
	return nil
}

func isLuaConfig() (bool, error) {
	response, err := Hyprctl("j/status")
	if err != nil {
		return false, err
	}

	var status struct {
		ConfigProvider string `json:"configProvider"`
	}
	// Versions without Lua support don't know this request and reply with plain text
	if json.Unmarshal(response, &status) != nil {
		return false, nil
	}
	return status.ConfigProvider == "lua", nil
}

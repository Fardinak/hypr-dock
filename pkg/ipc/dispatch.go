package ipc

import (
	"fmt"
	"log"
	"strings"

	"github.com/goccy/go-json"
)

// ActivateWindow focuses the window
func ActivateWindow(client Client) error {
	err := focusWindow(client.Address)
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

package action

import (
	"os/exec"
	"strings"
)

// AutoCommand is the config value that picks a command from what is installed
const AutoCommand = "auto"

// hyprlauncher is last: it comes with the Hyprland ecosystem, so any other
// installed launcher is more likely to be the one in use
var launchers = []string{
	"walker",
	"fuzzel",
	"rofi -show drun",
	"wofi --show drun",
	"tofi-drun --drun-launch=true",
	"nwg-drawer",
	"hyprlauncher",
}

// The default handler of inode/directory is not used: without an explicit
// choice it can be any program, such as a terminal, that can't open trash:///
var trashViewers = []string{
	"dolphin trash:///",
	"nautilus trash:///",
	"nemo trash:///",
	"thunar trash:///",
	"caja trash:///",
	"pcmanfm-qt trash:///",
	"pcmanfm trash:///",
	"xdg-open trash:///",
}

// LauncherCommand returns the command to open the app launcher,
// or "" when none is configured or installed
func LauncherCommand(configured string) string {
	return resolve(configured, launchers, installed)
}

// TrashCommand returns the command to open the trash,
// or "" when none is configured or installed
func TrashCommand(configured string) string {
	return resolve(configured, trashViewers, installed)
}

func resolve(configured string, candidates []string, installed func(string) bool) string {
	if configured != "" && configured != AutoCommand {
		return configured
	}

	for _, candidate := range candidates {
		if installed(strings.Fields(candidate)[0]) {
			return candidate
		}
	}

	return ""
}

func installed(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}

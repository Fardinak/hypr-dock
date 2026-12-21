# hypr-dock
### Interactive dock panel for Hyprland

Translations: [`Русский`](README_RU.md)

<img width="1360" height="768" alt="250725_16h02m52s_screenshot" src="https://github.com/user-attachments/assets/041d2cf6-13ba-4c89-a960-1903073ff2d4" />
<img width="1360" height="768" alt="250725_16h03m09s_screenshot" src="https://github.com/user-attachments/assets/0c1ad8ca-37c1-4fd6-a48d-46f74c2d2609" />

[![YouTube](https://img.shields.io/badge/YouTube-Video-FF0000?logo=youtube)](https://youtu.be/HHUZWHfNAl0?si=ZrRv2ggnPBEBS5oY)
[![AUR](https://img.shields.io/badge/AUR-Package-1793D1?logo=arch-linux)](https://aur.archlinux.org/packages/hypr-dock)

## Installation

### Dependencies

- `go` (make)
- `gtk3`
- `gtk-layer-shell`

### Installation
! The first build may take a very long time due to gtk3 bindings !
```bash
git clone https://github.com/lotos-linux/hypr-dock.git
cd hypr-dock
make get
make build
make install
```

### Uninstallation
```bash
make uninstall
```

### Local run (dev mode)
```bash
make exec
```

## Running

### Launch parameters:

```text
  -config string
    	config file (default "~/.config/hypr-dock")
  -dev
    	enable developer mode
  -log-level string
    	log level (default "info")
  -theme string
    	theme dir
```
#### All parameters are optional.

Default configuration and themes are installed in `/etc/hypr-dock`
On first run, they are copied to `~/.config/hypr-dock`
### Add to `hyprland.conf`:

```text
exec-once = hypr-dock
bind = Super, D, exec, hypr-dock
```

#### With a Lua config (`hyprland.lua`):

```lua
hl.on("hyprland.start", function() hl.exec_cmd("hypr-dock") end)
hl.bind("SUPER + D", hl.dsp.exec_cmd("hypr-dock"))
```

### And configure blur if needed
```text
layerrule = blur true,match:namespace hypr-dock
layerrule = ignore_alpha 0,match:namespace hypr-dock
layerrule = blur true,match:namespace dock-popup
layerrule = ignore_alpha 0,match:namespace dock-popup
layerrule = no_anim true,match:namespace dock-drag
```

#### The dock only supports one running instance, so running it again will close the previous one.

## Configuration

#### !Important!
If you already had `hypr-dock` installed or you are updating, please note that starting from version 1.2.0, an `ini`-like configuration format is now used. If you have old configs remaining in your user folder, be sure to delete or move them. Then simply adapt your settings to the new format.

### Available parameters in `hypr-dock.conf`

```ini
[General]
CurrentTheme = lotos

# Icon size (px) (default 23)
IconSize = 23

# Window overlay layer height (background, bottom, top, overlay) (default top)
Layer = top

# Exclusive Zone (true, false) (default true)
Exclusive = true

# SmartView (true, false) (default false)
SmartView = false

# Window position on screen (top, bottom, left, right) (default bottom)
Position = bottom

# Delay before hiding the dock (ms) (default 400)
AutoHideDelay = 400   # Only for SmartView

# Use system gap (true, false) (default true)
SystemGapUsed = true

# Indent from the edge of the screen (px) (default 8)
Margin = 8

# Distance of the context menu from the window (px) (default 5)
ContextPos = 5

# Unread count badges on icons (true, false) (default true)
Badges = true

[General.preview]
# Window thumbnail mode selection (none, live, static) (default none)
Mode = none
# "none"   - disabled (text menus)
# "static" - last window frame
# "live"   - window streaming
      
# !WARNING! 
# BY SETTING "Mode" TO "live" OR "static", YOU AGREE TO THE CAPTURE 
# OF WINDOW CONTENTS.
# THE "HYPR-DOCK" PROGRAM DOES NOT COLLECT, STORE, OR TRANSMIT ANY DATA.
# WINDOW CAPTURE OCCURS ONLY FOR THE DURATION OF THE THUMBNAIL DISPLAY!
#   
# Source code: https://github.com/lotos-linux/hypr-dock

# Live preview fps (0 - ∞) (default 30)
FPS = 30

# Live preview bufferSize (1 - 20) (default 5)
BufferSize = 5

# Popup show/hide/move delays (ms)
ShowDelay = 500  # (default 500)
HideDelay = 350  # (default 350)
MoveDelay = 100  # (default 100)

[General.launcher]
# App launcher button at the start of the dock (true, false) (default true)
Enable = true

# Icon name or path to an image (default view-app-grid-symbolic)
Icon = view-app-grid-symbolic

# Command to run on click (default auto)
# "auto" - first installed of walker, fuzzel, rofi, wofi, tofi, nwg-drawer, hyprlauncher
Command = auto

[General.trash]
# Trash button at the end of the dock (true, false) (default true)
Enable = true

# Icon name or path to an image (default user-trash)
Icon = user-trash

# Command to run on click (default auto)
# "auto" - first installed of dolphin, nautilus, nemo, thunar, caja, pcmanfm-qt, pcmanfm, xdg-open
Command = auto
```
#### If a parameter is not specified, the default value will be used

## Understanding non-obvious parameters

### SmartView
Similar to auto-hide: if `true`, the dock stays beneath all windows, but moves the cursor to the screen edge - the dock rises above them

### Exclusive
Activates special layer behavior where tiling windows do not overlap the dock

### SystemGapUsed
- When `SystemGapUsed = true`, the dock sets its margin from the screen edge using values from the `hyprland` configuration, specifically `general:gaps_out` values, and dynamically updates when the `hyprland` configuration changes
- When `SystemGapUsed = false`, the margin from the screen edge is set by the `Margin` parameter

### General.preview
- `ShowDelay`, `HideDelay`, `MoveDelay` - preview popup action delays in milliseconds
- `FPS`, `BufferSize` - only used when `Mode = live`

#### Preview appearance settings are configured through theme files

### General.launcher, General.trash
The dock is laid out as `launcher, pinned apps | running unpinned apps | trash`. A separator is only shown when there is something on both sides of it.
- `Icon` - an icon name from your icon theme, or a full path to an image. Icons ending in `-symbolic` are drawn in the theme's text color
- `Command` - any shell command. `#` starts a comment, so it can't be used here
- With `Command = auto` and no known launcher installed, the launcher button is not shown

### Pinned applications are stored in `~/.local/share/hypr-dock/pinned`
To pin/unpin, open the application's context menu in the dock and click `pin`/`unpin`

Drag an icon with the left mouse button to move it. Dragging a running application between the pinned ones pins it there; dropping a pinned one far from the dock unpins it
#### Example
```text
firefox
code-oss
kitty
org.telegram.desktop
nemo
org.kde.ark
sublime_text
qt6ct
one.ablaze.floorp
```
You can edit it manually. But why? ¯\_(ツ)_/¯

### Minimized windows
Hyprland has no native minimize, so a window on the special workspace `special:minimized` counts as minimized. Its icon stays in the dock and its dot becomes a dash. Activating the window from the dock moves it to the current workspace and focuses it.

To minimize the active window with a key, add to `hyprland.conf`:
```text
bind = Super, M, movetoworkspacesilent, special:minimized
```
or to `hyprland.lua`:
```lua
hl.bind("SUPER + M", hl.dsp.window.move({ workspace = "special:minimized", follow = false }))
```

### Unread badges
With `Badges = true`, icons show the unread count of apps that announce it with the Unity launcher API (`com.canonical.Unity.LauncherEntry` on D-Bus). There is nothing to set up in the dock, but the app has to support it: some have an option for it, and some only announce the count on certain desktops.

To see what your apps announce:
```bash
dbus-monitor --session "type='signal',interface='com.canonical.Unity.LauncherEntry'"
```
The count is shown on the app whose `.desktop` file name is in the message.

## Themes

#### Themes are located in `~/.config/hypr-dock/themes/`

### A theme consists of
- `theme.conf`
- `style.css`
- A folder with `svg` files for indicating the number of running applications (see [themes_EN.md](https://github.com/lotos-linux/hypr-dock/blob/main/docs/customize/themes_EN.md))

### Theme config
```ini
[Theme]
# Distance between elements (px) (default 9)
Spacing = 5


[Theme.preview]
# Size (px) (default 120)
Size = 120

# Image/Stream border-radius (px) (default 0)
BorderRadius = 0

# Popup padding (px) (default 10)
Padding = 10
```
#### Customize `style.css` as you wish. Detailed styling documentation will be provided later.
package item

import (
	"log"
	"slices"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"
	"github.com/hashicorp/go-hclog"

	"hypr-dock/internal/desktop"
	layerinfo "hypr-dock/internal/layerInfo"

	"hypr-dock/internal/pkg/indicator"
	"hypr-dock/internal/pkg/pinned"
	"hypr-dock/internal/pkg/utils"
	"hypr-dock/internal/settings"

	"hypr-dock/pkg/ipc"
)

type Item struct {
	Windows        map[string]*ipc.Client
	App            *desktop.App
	ClassName      string
	Button         *gtk.Button
	ButtonBox      *gtk.Box
	IndicatorImage *gtk.Image
	BadgeLabel     *gtk.Label

	Settings   *settings.Settings
	List       map[string]*Item
	PinnedList *[]string

	// the current button press became a drag, its release is not a click
	Dragged bool

	// OnPinToggle is called after the item is pinned, unpinned or removed by it
	OnPinToggle func()

	log hclog.Logger
}

func New(className string, settings *settings.Settings, log hclog.Logger) (*Item, error) {
	app, err := desktop.New(className)
	if err != nil {
		log.Error("Error reading desktop file", "error", err)
	}

	box, button, indicatorImage, err := NewButton(className, app.GetIcon(), app.GetName(), settings, log)
	if err != nil {
		return nil, err
	}

	badgeLabel, err := addBadge(box, button)
	if err != nil {
		log.Error("Unable to create badge", "className", className, "error", err)
	}

	return &Item{
		Windows:        map[string]*ipc.Client{},
		IndicatorImage: indicatorImage,
		BadgeLabel:     badgeLabel,
		Button:         button,
		ButtonBox:      box,
		App:            app,
		ClassName:      className,

		Settings:   settings,
		List:       nil,
		PinnedList: nil,

		log: log,
	}, nil
}

// NewButton creates a dock button with an empty windows indicator
func NewButton(name, icon, tooltip string, settings *settings.Settings, log hclog.Logger) (*gtk.Box, *gtk.Button, *gtk.Image, error) {
	orientation := gtk.ORIENTATION_VERTICAL
	switch settings.Position {
	case "left", "right":
		orientation = gtk.ORIENTATION_HORIZONTAL
	}

	box, err := gtk.BoxNew(orientation, 0)
	if err != nil {
		return nil, nil, nil, err
	}

	button, err := gtk.ButtonNew()
	if err != nil {
		return nil, nil, nil, err
	}

	indicatorImage, err := indicator.New(0, 0, settings)
	if err == nil {
		appendInducator(box, indicatorImage, settings.Position)
	} else {
		log.Error("Unable to create windows indicator", "name", name, "error", err)
	}

	image, err := utils.CreateButtonImage(icon, settings.IconSize)
	if err == nil {
		button.SetImage(image)
	} else {
		log.Error("Unable to create image", "error", err)
	}

	button.SetName(name)
	button.SetTooltipText(tooltip)
	utils.SetCursorPointer(button.ToWidget())

	box.Add(button)

	return box, button, indicatorImage, nil
}

func (i *Item) RemoveWindow(windowAddress string) {
	delete(i.Windows, windowAddress)
	i.UpdateIndicator()

	if len(i.Windows) == 0 && i.Settings.Preview.Mode != "none" {
		i.Button.SetTooltipText(i.App.GetName())
	}
}

func (i *Item) AddWindow(ipcClient ipc.Client) {
	i.Windows[ipcClient.Address] = &ipcClient
	i.UpdateIndicator()

	if i.Settings.Preview.Mode != "none" {
		i.Button.SetTooltipText("")
	}
}

// UpdateIndicator redraws the indicator for the current windows
func (i *Item) UpdateIndicator() {
	if i.IndicatorImage != nil {
		i.IndicatorImage.Destroy()
	}

	minimized := 0
	for _, window := range i.Windows {
		if window.IsMinimized() {
			minimized++
		}
	}

	indicatorImage, err := indicator.New(len(i.Windows), minimized, i.Settings)
	if err == nil {
		appendInducator(i.ButtonBox, indicatorImage, i.Settings.Position)
	} else {
		i.log.Error("Unable to update windows indicator", "className", i.ClassName, "error", err)
	}
	i.IndicatorImage = indicatorImage
}

func (i *Item) IsPinned() bool {
	return slices.Contains(*i.PinnedList, i.ClassName)
}

func (i *Item) TogglePin() {
	list := i.PinnedList
	className := i.ClassName

	pin := i.IsPinned()
	running := len(i.Windows) > 0

	if pin {
		*list = slices.DeleteFunc(*list, func(name string) bool {
			return name == className
		})
		i.log.Trace("Remove", className)
	}

	if pin && !running {
		i.Remove()
	}

	if !pin {
		*list = append(*list, className)
		i.log.Trace("Add", className)
	}

	if i.OnPinToggle != nil {
		i.OnPinToggle()
	}

	i.SavePinned()
}

func (i *Item) SavePinned() {
	file := i.Settings.PinnedPath
	err := pinned.Save(file, *i.PinnedList)
	if err != nil {
		i.log.Error("Failed to save pinned list", "file", file, "error", err)
		return
	}

	i.log.Trace("File saved successfully!", "file", file)
}

func (i *Item) Remove() {
	i.ButtonBox.Destroy()
	delete(i.List, i.ClassName)
}

type Position struct {
	X, Y       int
	CX, CY     int
	RelX, RelY int

	W, H    int
	Monitor *gdk.Monitor
}

func (i *Item) GetCord() (*Position, error) {
	margin := i.Settings.ContextPos
	pos := i.Settings.Position
	v := i.Button

	result := &Position{
		RelX: v.GetAllocation().GetX(),
		RelY: v.GetAllocation().GetY(),

		W: v.GetAllocatedWidth(),
		H: v.GetAllocatedHeight(),

		X: 0,
		Y: 0,
	}

	// get main layer info
	dock, err := layerinfo.GetDock()
	if err != nil {
		return nil, err
	}

	// Add monitor offset
	hyprMonitor, err := ipc.SearchMonitorByName(dock.Monitor)
	if err != nil {
		i.log.Error("Error getting monitor:", "error", err)
	}

	log.Println(dock.Y, hyprMonitor.Height)

	// get coord with centring
	switch pos {
	case "bottom":
		result.CX = result.X + dock.X + result.RelX + result.W/2
		result.CY = result.Y + margin + dock.H + (hyprMonitor.Height - (dock.Y + dock.H))
	case "top":
		result.CX = result.X + dock.X + result.RelX + result.W/2
		result.CY = result.Y + margin + dock.H + dock.Y
	case "left":
		result.CX = result.X + margin + dock.W + dock.X
		result.CY = result.Y + dock.Y + result.RelY + result.H/2
	case "right":
		result.CX = result.X + margin + dock.W + (hyprMonitor.Width - (dock.X + dock.W))
		result.CY = result.Y + dock.Y + result.RelY + result.H/2
	}

	// get absolute coord
	result.X = result.RelX + dock.X
	result.Y = result.RelY + dock.Y

	// Monitor
	display, err := gdk.DisplayGetDefault()
	if err != nil {
		return result, err
	}

	monitor, err := display.GetMonitorAtPoint(result.X, result.Y)
	if err != nil {
		return result, err
	}

	result.Monitor = monitor

	return result, nil
}

func appendInducator(parent *gtk.Box, child *gtk.Image, pos string) {
	child.SetName("indicator")

	switch pos {
	case "left", "top":
		parent.PackStart(child, false, false, 0)
		parent.ReorderChild(child, 0)
	case "bottom", "right":
		parent.PackEnd(child, false, false, 0)
	}
}

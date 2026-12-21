package app

import (
	"fmt"
	"os"
	"slices"

	"github.com/gotk3/gotk3/gtk"

	"hypr-dock/internal/action"
	"hypr-dock/internal/btnctl"
	"hypr-dock/internal/hypr/hyprOpt"
	"hypr-dock/internal/item"
	"hypr-dock/internal/pkg/utils"
	"hypr-dock/internal/sections"
	"hypr-dock/internal/state"
	"hypr-dock/pkg/ipc"
)

func BuildApp(appState *state.State) *gtk.Box {
	settings := appState.GetSettings()
	orientation := appState.GetLayerctl().GetOrientation()
	log := appState.GetLogger()

	app, err := gtk.BoxNew(orientation, 0)
	if err != nil {
		log.Error("Unable to create gtk box:", "package", "app", "err", err)
		os.Exit(2)
	}

	initMargin(app, appState)
	app.SetName("app")

	// The window is as long as the screen edge, see layering.SetPosition. Only
	// the dock itself takes clicks.
	app.Connect("size-allocate", func() {
		area := app.GetAllocation()
		utils.SetInputArea(appState.GetWindow(), area.GetX(), area.GetY(), area.GetWidth(), area.GetHeight())
	})
	if orientation == gtk.ORIENTATION_HORIZONTAL {
		app.SetHAlign(gtk.ALIGN_CENTER)
	} else {
		app.SetVAlign(gtk.ALIGN_CENTER)
	}

	itemsBox, _ := gtk.BoxNew(orientation, settings.Spacing)
	itemsBox.SetName("items-box")

	switch orientation {
	case gtk.ORIENTATION_HORIZONTAL:
		itemsBox.SetMarginEnd(int(float64(settings.Spacing) * 0.8))
		itemsBox.SetMarginStart(int(float64(settings.Spacing) * 0.8))
	case gtk.ORIENTATION_VERTICAL:
		itemsBox.SetMarginBottom(int(float64(settings.Spacing) * 0.8))
		itemsBox.SetMarginTop(int(float64(settings.Spacing) * 0.8))
	}

	launcher := action.NewLauncher(settings, log)
	trash := action.NewTrash(settings, log)

	dockSections, err := sections.New(itemsBox, launcher, trash)
	if err != nil {
		log.Error("Unable to create dock sections:", "package", "app", "err", err)
		os.Exit(2)
	}

	appState.SetSections(dockSections)
	if err := btnctl.InitDragStyle(); err != nil {
		log.Error("Unable to load drag style", "error", err)
	}
	renderItems(appState)
	app.Add(itemsBox)

	return app
}

func renderItems(appState *state.State) {
	clients, _ := ipc.GetClients()

	for _, className := range *appState.GetPinned() {
		InitNewItemInClass(className, appState)
	}

	for _, ipcClient := range clients {
		InitNewItemInIPC(ipcClient, appState)
	}

	ipc.DispatchEvent("hd>>dock-render-finish")
}

func InitNewItemInIPC(ipcClient ipc.Client, appState *state.State) {
	list := appState.GetList()
	className := ipcClient.Class

	if className == "" {
		className = utils.NormaliseTitle(ipcClient.InitialTitle)
	}

	pin := slices.Contains(*appState.GetPinned(), className)
	added := list.Get(className) != nil

	if !pin && !added {
		InitNewItemInClass(className, appState)
	}

	list.Get(className).AddWindow(ipcClient)
	appState.GetWindow().ShowAll()
}

func InitNewItemInClass(className string, appState *state.State) {
	log := appState.GetLogger()

	list := appState.GetList()
	item, err := item.New(className, appState.GetSettings(), appState.GetLogger())
	if err != nil {
		log.Error("Unable to creat app item", "err", err)
		return
	}

	item.List = list.GetMap()
	item.PinnedList = appState.GetPinned()
	btnctl.Dispatch(item, appState)
	list.Add(className, item)
	item.SetBadge(appState.GetBadges().Get(item.App.GetID()))

	dockSections := appState.GetSections()
	dockSections.Place(item.ButtonBox, item.IsPinned())

	item.OnPinToggle = func() {
		if list.Get(className) == nil {
			// Unpinned without windows, so it is gone
			dockSections.Refresh()
			return
		}
		dockSections.Place(item.ButtonBox, item.IsPinned())
	}

	appState.GetWindow().ShowAll()
}

func RemoveApp(address string, appState *state.State) {
	item, _, err := appState.GetList().SearchWindow(address)
	if err != nil {
		return
	}

	lastWindow := len(item.Windows) == 1
	pin := slices.Contains(*appState.GetPinned(), item.ClassName)

	if lastWindow && !pin {
		item.Remove()
		appState.GetSections().Refresh()
		return
	}

	item.RemoveWindow(address)

	appState.GetWindow().ShowAll()
}

func MoveWindow(ipcClient ipc.Client, appState *state.State) {
	item, client, err := appState.GetList().SearchWindow(ipcClient.Address)
	if err != nil {
		return
	}

	wasMinimized := client.IsMinimized()
	client.Workspace = ipcClient.Workspace

	if client.IsMinimized() != wasMinimized {
		item.UpdateIndicator()
		appState.GetWindow().ShowAll()
	}
}

func ChangeWindowTitle(address string, title string, appState *state.State) {
	_, client, err := appState.GetList().SearchWindow(address)
	if err != nil {
		return
	}

	client.Title = title
}

func initMargin(app *gtk.Box, appState *state.State) {
	log := appState.GetLogger()

	settings := appState.GetSettings()
	position := settings.Position
	defMargin := settings.Margin

	if !settings.SystemGapUsed {
		setMargin(app, position, defMargin)
		return
	}

	margin, err := hyprOpt.GetGap()
	if err != nil {
		log.Error("Failed to get gaps, indent set from settings", "error", err)
		setMargin(app, position, defMargin)
		return
	}

	setMargin(app, position, margin...)

	hyprOpt.GapChangeEvent(func(gaps []int) {
		setMargin(app, position, gaps...)
		fmt.Println(gaps)
	})
}

func setMargin(app *gtk.Box, position string, margin ...int) {
	if len(margin) == 1 {
		switch position {
		case "bottom":
			app.SetMarginBottom(margin[0])
		case "left":
			app.SetMarginStart(margin[0])
		case "right":
			app.SetMarginEnd(margin[0])
		case "top":
			app.SetMarginTop(margin[0])
		}
	}

	if len(margin) == 4 {
		switch position {
		case "top":
			app.SetMarginTop(margin[0])
		case "right":
			app.SetMarginEnd(margin[1])
		case "bottom":
			app.SetMarginBottom(margin[2])
		case "left":
			app.SetMarginStart(margin[3])
		}
	}
}

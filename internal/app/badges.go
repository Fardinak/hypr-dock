package app

import (
	"github.com/godbus/dbus/v5"
	"github.com/gotk3/gotk3/glib"

	"hypr-dock/internal/badge"
	"hypr-dock/internal/state"
)

// InitBadges starts showing unread counts on the icons
func InitBadges(appState *state.State) {
	if !appState.GetSettings().Badges {
		return
	}

	log := appState.GetLogger()
	counts := appState.GetBadges()

	// Counts and widgets are only touched from the gtk thread
	err := badge.Listen(badge.Handler{
		OnUpdate: func(sender string, appID string, properties map[string]dbus.Variant) {
			glib.IdleAdd(func() {
				counts.Update(sender, appID, properties)
				log.Debug("Badge updated", "app", appID, "count", counts.Get(appID))
				refreshBadges(appID, appState)
			})
		},
		OnLeave: func(sender string) {
			glib.IdleAdd(func() {
				for _, appID := range counts.RemoveSender(sender) {
					refreshBadges(appID, appState)
				}
			})
		},
	})
	if err != nil {
		log.Error("Unread badges are not available", "error", err)
	}
}

func refreshBadges(appID string, appState *state.State) {
	for _, item := range appState.GetList().GetMap() {
		if item.App.GetID() == appID {
			item.SetBadge(appState.GetBadges().Get(appID))
		}
	}
}

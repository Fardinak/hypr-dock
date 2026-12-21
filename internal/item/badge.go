package item

import (
	"github.com/gotk3/gotk3/gtk"

	"hypr-dock/internal/badge"
)

// BadgeStyle is the look of badges in themes that do not style them
const BadgeStyle = `
#badge {
  background-color: #e5484d;
  color: #ffffff;
  font-size: 9px;
  font-weight: bold;
  /* 14x14 with the padding: a circle for one digit, a pill for more */
  min-width: 8px;
  min-height: 14px;
  padding: 0 3px;
  border-radius: 7px;
}
`

// addBadge puts a hidden badge over the corner of the button, which is already in the box
func addBadge(box *gtk.Box, button *gtk.Button) (*gtk.Label, error) {
	overlay, err := gtk.OverlayNew()
	if err != nil {
		return nil, err
	}

	label, err := gtk.LabelNew("")
	if err != nil {
		return nil, err
	}

	label.SetName("badge")
	label.SetHAlign(gtk.ALIGN_END)
	label.SetVAlign(gtk.ALIGN_START)
	// The window calls ShowAll on every change, it must not reveal an empty badge
	label.SetNoShowAll(true)

	box.Remove(button)
	overlay.Add(button)
	overlay.AddOverlay(label)
	// Clicks and hover belong to the button
	overlay.SetOverlayPassThrough(label, true)
	box.Add(overlay)

	return label, nil
}

// SetBadge shows the count over the icon, or hides the badge if there is nothing to show
func (i *Item) SetBadge(count int64) {
	if i.BadgeLabel == nil {
		return
	}

	text := badge.Text(count)
	i.BadgeLabel.SetText(text)
	i.BadgeLabel.SetVisible(text != "")
}

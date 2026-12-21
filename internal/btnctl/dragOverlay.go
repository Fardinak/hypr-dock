package btnctl

import (
	"math"
	"strings"

	"github.com/dlasky/gotk3-layershell/layershell"
	"github.com/gotk3/gotk3/cairo"
	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"

	"hypr-dock/internal/item"
	"hypr-dock/internal/pkg/utils"
)

// time to get an empty frame on the screen, ms
const overlayCloseDelay = 100

// dragCss is loaded below the theme, which can override it.
const dragCss = `
.dragging { opacity: 0.35; transition: opacity 150ms ease-out; }
#drag-overlay, #drag-overlay layout, #drag-icon { background: none; }
#drag-unpin {
	padding: 2px 8px;
	border-radius: 8px;
	background-color: #c62828;
	color: #ffffff;
}
`

// InitDragStyle loads the default look of a drag.
func InitDragStyle() error {
	provider, err := gtk.CssProviderNew()
	if err != nil {
		return err
	}
	if err := provider.LoadFromData(dragCss); err != nil {
		return err
	}

	screen, err := gdk.ScreenGetDefault()
	if err != nil {
		return err
	}
	gtk.AddProviderForScreen(screen, provider, gtk.STYLE_PROVIDER_PRIORITY_SETTINGS)
	return nil
}

// dragOverlay is a set of transparent windows, one per monitor, that exist only
// during a drag. The dock itself gets no events once the pointer is outside it.
type dragOverlay struct {
	windows []*gtk.Window
	icons   []*dragIcon
}

func newDragOverlay(d *drag) (*dragOverlay, error) {
	display, err := gdk.DisplayGetDefault()
	if err != nil {
		return nil, err
	}

	overlay := &dragOverlay{}
	for i := 0; i < display.GetNMonitors(); i++ {
		monitor, err := display.GetMonitor(i)
		if err != nil {
			overlay.destroy()
			return nil, err
		}
		if err := overlay.add(d, monitor); err != nil {
			overlay.destroy()
			return nil, err
		}
	}
	return overlay, nil
}

func (o *dragOverlay) add(d *drag, monitor *gdk.Monitor) error {
	targets, err := dragTargets()
	if err != nil {
		return err
	}
	window, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	if err != nil {
		return err
	}
	o.windows = append(o.windows, window)
	window.SetName("drag-overlay")

	layershell.InitForWindow(window)
	layershell.SetNamespace(window, "dock-drag")
	layershell.SetMonitor(window, monitor)
	layershell.SetLayer(window, layershell.LAYER_SHELL_LAYER_OVERLAY)
	layershell.SetExclusiveZone(window, -1) // cover panels too
	for _, edge := range []layershell.LayerShellEdgeFlags{
		layershell.LAYER_SHELL_EDGE_TOP,
		layershell.LAYER_SHELL_EDGE_BOTTOM,
		layershell.LAYER_SHELL_EDGE_LEFT,
		layershell.LAYER_SHELL_EDGE_RIGHT,
	} {
		layershell.SetAnchor(window, edge, true)
	}

	area := monitor.GetGeometry()
	left, top := area.GetX(), area.GetY()
	dockX, dockY := d.dock.X+d.dock.W/2, d.dock.Y+d.dock.H/2
	otherMonitor := dockX < left || dockX >= left+area.GetWidth() ||
		dockY < top || dockY >= top+area.GetHeight()

	icon, err := newDragIcon(d.item, window, left, top)
	if err != nil {
		return err
	}
	o.icons = append(o.icons, icon)

	window.DragDestSet(gtk.DEST_DEFAULT_MOTION|gtk.DEST_DEFAULT_DROP, targets, gdk.ACTION_MOVE)
	window.Connect("drag-motion", func(_ *gtk.Window, _ *gdk.DragContext, x, y int, _ uint) bool {
		if activeDrag == d {
			d.move(float64(left+x), float64(top+y), otherMonitor)
		}
		return true
	})
	window.Connect("drag-drop", func() bool {
		d.drop = true
		return true
	})

	// The pointer only moves here after the drag. If its end was missed, do not
	// leave the screen covered.
	window.AddEvents(int(gdk.POINTER_MOTION_MASK))
	window.Connect("motion-notify-event", func() {
		if activeDrag == d {
			d.release()
		}
	})

	window.ShowAll()
	icon.canvas.Hide()
	icon.label.Hide()
	return nil
}

// render draws the icon. Each window shows the part that is on its monitor.
func (o *dragOverlay) render(look iconLook) {
	for _, icon := range o.icons {
		icon.render(look)
	}
}

// ignoreInput lets clicks through while the icon is still moving to its place.
func (o *dragOverlay) ignoreInput() {
	for _, window := range o.windows {
		utils.SetInputArea(window, 0, 0, 0, 0)
	}
}

// close removes the overlay at the end of a drag. Hyprland animates a closing
// window with its last picture, so an empty one has to be shown first, or the
// icon would appear once more.
func (o *dragOverlay) close() {
	o.render(iconLook{})
	o.ignoreInput()
	glib.TimeoutAdd(overlayCloseDelay, o.destroy)
}

func (o *dragOverlay) destroy() {
	for _, window := range o.windows {
		window.Destroy()
	}
	o.windows, o.icons = nil, nil
}

// hideDragIcon replaces GTK's own icon with an empty one. Hyprland ignores the
// hotspot of a drag icon, so it can not be centered on the pointer.
func hideDragIcon(context *gdk.DragContext) {
	empty, err := gtk.BoxNew(gtk.ORIENTATION_HORIZONTAL, 0)
	if err != nil {
		return
	}
	empty.SetName("drag-icon")
	empty.SetSizeRequest(1, 1)
	empty.Show()
	gtk.DragSetIconWidget(context, empty, 0, 0)
}

// dragIcon is the dragged icon in an overlay window. Hyprland shows its own
// cursor during a drag, so the icon has to tell that dropping will unpin.
type dragIcon struct {
	left, top int // of the monitor
	size      int

	layout *gtk.Layout
	canvas *gtk.DrawingArea // twice the size of the icon, with room to scale it
	label  *gtk.Label
	look   iconLook
}

func newDragIcon(it *item.Item, window *gtk.Window, left, top int) (*dragIcon, error) {
	size := it.Settings.IconSize

	layout, err := gtk.LayoutNew(nil, nil)
	if err != nil {
		return nil, err
	}
	canvas, err := gtk.DrawingAreaNew()
	if err != nil {
		return nil, err
	}
	label, err := gtk.LabelNew("Unpin")
	if err != nil {
		return nil, err
	}

	// sharp on any monitor, also when scaled up
	surface, err := loadIcon(it.App.GetIcon(), size, max(2, it.Button.GetScaleFactor()))
	if err != nil {
		return nil, err
	}

	icon := &dragIcon{left: left, top: top, size: size, layout: layout, canvas: canvas, label: label}

	canvas.SetSizeRequest(size*2, size*2)
	canvas.Connect("draw", func(_ *gtk.DrawingArea, context *cairo.Context) {
		half := float64(size) / 2
		// the part of the position that is smaller than a pixel
		context.Translate(float64(size)+fraction(icon.look.x), float64(size)+fraction(icon.look.y))
		context.Scale(icon.look.scale, icon.look.scale)
		context.SetSourceSurface(surface, -half, -half)
		context.PaintWithAlpha(icon.look.alpha)
	})

	label.SetName("drag-unpin")
	layout.Put(canvas, 0, 0)
	layout.Put(label, 0, 0)
	window.Add(layout)

	return icon, nil
}

func (i *dragIcon) render(look iconLook) {
	if look == i.look {
		return
	}
	i.look = look

	x, y := int(math.Floor(look.x))-i.left, int(math.Floor(look.y))-i.top
	i.canvas.SetVisible(look.alpha > 0)
	i.layout.Move(i.canvas, x-i.size/2, y-i.size/2)
	i.canvas.QueueDraw()

	i.label.SetVisible(look.label > 0)
	if look.label > 0 {
		_, width := i.label.GetPreferredWidth()
		i.label.SetOpacity(look.label)
		// slides out from under the icon
		i.layout.Move(i.label, x+(i.size-width)/2, y+i.size+int(math.Round(6*look.label)))
	}
}

// loadIcon loads the picture utils.CreateImage shows, for drawing it by hand.
func loadIcon(source string, size, scaleFactor int) (*cairo.Surface, error) {
	theme, err := gtk.IconThemeGetDefault()
	if err != nil {
		return nil, err
	}

	var pixbuf *gdk.Pixbuf
	if strings.Contains(source, "/") {
		pixbuf, err = gdk.PixbufNewFromFileAtSize(source, size*scaleFactor, size*scaleFactor)
	} else {
		pixbuf, err = theme.LoadIcon(source, size*scaleFactor, gtk.ICON_LOOKUP_FORCE_SIZE)
	}
	if err != nil {
		pixbuf, err = theme.LoadIcon("image-missing", size*scaleFactor, gtk.ICON_LOOKUP_FORCE_SIZE)
	}
	if err != nil {
		return nil, err
	}

	return gdk.CairoSurfaceCreateFromPixbuf(pixbuf, scaleFactor, nil)
}

func fraction(value float64) float64 {
	return value - math.Floor(value)
}

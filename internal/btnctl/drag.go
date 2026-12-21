package btnctl

import (
	"math"
	"slices"
	"time"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"

	"hypr-dock/internal/item"
	layerinfo "hypr-dock/internal/layerInfo"
	"hypr-dock/internal/state"
)

const (
	dragTarget = "application/x-hypr-dock-item"

	// GTK's default drag threshold, px
	dragThreshold = 8

	// how far from the dock, in icon sizes, a dropped item is unpinned
	unpinDistance = 2

	// noGap means that dropping changes nothing
	noGap = -1
)

type dragPhase int

const (
	dragging dragPhase = iota // following the pointer
	landing                   // released: the icon moves to its place
	closing                   // the item is in its place, the old one closes
)

// drag is a dock item being moved. Until it lands the item itself stays in its
// place as a ghost, and a gap shows where it would go.
type drag struct {
	appState *state.State
	item     *item.Item
	pinned   bool

	overlay *dragOverlay
	dock    layerinfo.Layer // geometry at the start
	phase   dragPhase
	drop    bool // dropped, not cancelled
	unpin   bool // dropping here unpins the item

	// Space between items, from 0 to 1 place. All of them go to 0, except the
	// one at gapAt if there is a gap.
	gaps  map[gapPlace]float64
	gap   bool
	gapAt gapPlace
	place int // px along the dock that one item takes, with spacing

	icon               iconLook
	shown              float64 // opacity of the item in the dock, fades when unpinned
	offsetX, offsetY   float64 // from the pointer to where the icon is, closing in
	pointerX, pointerY float64
	seen               bool // the pointer position is known

	lastTick     time.Time
	phaseStarted time.Time
	frames       int // since the phase started
}

// gapPlace is where a gap can be: before an item, or at the end of a section.
// The end of the pins is not the same as before the first unpinned app: there
// is a separator between them.
type gapPlace struct {
	before    *item.Item
	pinnedEnd bool
}

var (
	endOfPins = gapPlace{pinnedEnd: true}
	endOfApps = gapPlace{}
)

// activeDrag is only touched from the GTK main thread; there is one pointer,
// so there is at most one drag.
var activeDrag *drag

// dragSource lets the item be dragged to another place, or out of the dock.
func dragSource(it *item.Item, appState *state.State) {
	log := appState.GetLogger()

	targets, err := dragTargets()
	if err != nil {
		log.Error("Unable to create drag target", "error", err)
		return
	}
	it.Button.DragSourceSet(gdk.BUTTON1_MASK, targets, gdk.ACTION_MOVE)

	var pressX, pressY float64
	it.Button.Connect("button-press-event", func(_ *gtk.Button, e *gdk.Event) {
		it.Dragged = false
		pressX, pressY = gdk.EventButtonNewFromEvent(e).MotionVal()
	})

	// Hyprland releases the button once the pointer leaves the dock. On a quick
	// move that comes before GTK starts the drag, and must not count as a click.
	// Connected before the click handlers, so that they see the flag.
	it.Button.Connect("button-release-event", func(_ *gtk.Button, e *gdk.Event) {
		x, y := gdk.EventButtonNewFromEvent(e).MotionVal()
		if math.Hypot(x-pressX, y-pressY) >= dragThreshold {
			it.Dragged = true
		}
	})

	it.Button.Connect("drag-begin", func(_ *gtk.Button, context *gdk.DragContext) {
		it.Dragged = true

		if err := beginDrag(it, context, appState); err != nil {
			log.Error("Unable to start dragging", "error", err)
		}
	})

	// skip the "drag cancelled" animation
	it.Button.Connect("drag-failed", func() bool { return true })

	it.Button.Connect("drag-end", func() {
		if activeDrag != nil && activeDrag.item == it {
			activeDrag.release()
		}
	})
	// the app was closed while dragging its item
	it.Button.Connect("destroy", func() {
		if activeDrag != nil && activeDrag.item == it && activeDrag.phase != closing {
			activeDrag.finish()
		}
	})
}

func dragTargets() ([]gtk.TargetEntry, error) {
	target, err := gtk.TargetEntryNew(dragTarget, gtk.TARGET_SAME_APP, 0)
	if err != nil {
		return nil, err
	}
	return []gtk.TargetEntry{*target}, nil
}

func beginDrag(it *item.Item, context *gdk.DragContext, appState *state.State) error {
	if activeDrag != nil {
		activeDrag.skip()
	}

	dock, err := layerinfo.GetDock()
	if err != nil {
		return err
	}

	d := &drag{
		appState: appState,
		item:     it,
		pinned:   it.IsPinned(),
		dock:     *dock,
		gaps:     map[gapPlace]float64{},
		icon:     iconLook{alpha: 1, scale: 1},
		shown:    1,
	}

	d.overlay, err = newDragOverlay(d)
	if err != nil {
		return err
	}
	hideDragIcon(context)
	activeDrag = d

	// the pointer leaves the dock as soon as the drag starts
	appState.GetLayerctl().SetHold(true)

	pv := appState.GetPV()
	pv.GetShowTimer().Stop()
	pv.GetMoveTimer().Stop()
	pv.Hide()

	d.place = d.itemSize() + appState.GetSettings().Spacing
	addClass(it, "dragging")

	d.phaseStarted = time.Now()
	d.lastTick = d.phaseStarted
	appState.GetWindow().AddTickCallback(func(*gtk.Widget, *gdk.FrameClock) bool {
		now := time.Now()
		d.step(now.Sub(d.lastTick))
		d.lastTick = now
		return activeDrag == d
	})

	return nil
}

// move updates the drag for a pointer position in global coordinates.
// otherMonitor is set when the pointer is not on the monitor of the dock.
func (d *drag) move(x, y float64, otherMonitor bool) {
	if d.phase != dragging {
		return
	}

	settings := d.appState.GetSettings()
	d.pointerX, d.pointerY = x, y

	if !d.seen {
		// lift the icon from its place, rather than jump to the pointer
		d.seen = true
		homeX, homeY := d.iconPlace(false)
		half := float64(settings.IconSize) / 2
		d.offsetX, d.offsetY = homeX-(x-half), homeY-(y-half)
	}

	far := distanceFromDock(d.dock, settings.Position, x, y) > float64(unpinDistance*settings.IconSize)
	outside := far || otherMonitor
	d.unpin = outside && d.pinned

	index := noGap
	if !outside {
		position := y
		if d.horizontal() {
			position = x
		}
		slots, self := d.slots()
		index = gapIndex(slots, self, position-d.origin())
	}

	d.gap = index != noGap
	if d.gap {
		items := shownItems(d.appState)
		d.gapAt = placeBefore(items, index, pinnedCount(items))
	}
	d.render()
}

// release is called when the pointer lets go.
func (d *drag) release() {
	if d.phase != dragging {
		return
	}

	if !d.drop {
		d.unpin = false
		d.gap = false
	}
	if d.unpin {
		if len(d.item.Windows) > 0 { // still shown: goes to the other unpinned apps
			items := shownItems(d.appState)
			if items[len(items)-1] != d.item {
				d.gap = true
				d.gapAt = endOfApps
			}
		}
	}

	d.enter(landing)
	d.overlay.ignoreInput()

	// Where the pointer is now is not known. If it is over the dock, it enters
	// again and that cancels the hide.
	d.appState.GetLayerctl().SendUnfocus()

	if !d.seen {
		d.skip()
	}
}

// land puts the item in its new place and applies the change.
func (d *drag) land() {
	items := shownItems(d.appState)
	self := slices.Index(items, d.item)
	leaves := d.gap || d.unpin && len(d.item.Windows) == 0

	if leaves && self != -1 {
		// the item fills the gap, and its old place closes
		if d.gap {
			delete(d.gaps, d.gapAt)
		}
		d.gaps[placeAfter(items, self, pinnedCount(items))] = 1
	}

	// pinning and unpinning move the item to the end of its new section
	switch {
	case d.unpin:
		if d.item.IsPinned() {
			d.item.TogglePin()
		}
	case d.gap:
		if !d.item.IsPinned() {
			d.item.TogglePin()
		}

		var before *gtk.Box
		if d.gapAt.before != nil {
			before = d.gapAt.before.ButtonBox
		}
		d.appState.GetSections().MovePin(d.item.ButtonBox, before)
		savePinOrder(d.item, d.appState)
	}

	removeClass(d.item, "dragging")
	d.gap = false
	d.applyGaps()
}

// skip ends the drag without the rest of its animation.
func (d *drag) skip() {
	d.release()
	if activeDrag == d && d.phase == landing {
		d.phase = closing
		d.land()
	}
	d.finish()
}

// finish cleans up. The change, if any, is applied before.
func (d *drag) finish() {
	if activeDrag != d {
		return
	}
	activeDrag = nil

	clear(d.gaps)
	d.applyGaps()
	removeClass(d.item, "dragging")
	d.item.ButtonBox.SetOpacity(1)

	d.overlay.close()
	d.appState.GetLayerctl().SetHold(false)
}

func (d *drag) enter(phase dragPhase) {
	d.phase = phase
	d.phaseStarted = time.Now()
	d.frames = 0
}

// itemSize returns the size of the dragged item along the dock.
func (d *drag) itemSize() int {
	if d.horizontal() {
		return d.item.ButtonBox.GetAllocatedWidth()
	}
	return d.item.ButtonBox.GetAllocatedHeight()
}

// origin is the global position of the dock window, along the dock.
func (d *drag) origin() float64 {
	if d.horizontal() {
		return float64(d.dock.X)
	}
	return float64(d.dock.Y)
}

// pinnedCount returns the number of pinned items, which are always first.
func pinnedCount(items []*item.Item) int {
	count := 0
	for _, it := range items {
		if it.IsPinned() {
			count++
		}
	}
	return count
}

// placeBefore returns the place among the pins before the item at index.
func placeBefore(items []*item.Item, index, pins int) gapPlace {
	if index >= pins {
		return endOfPins
	}
	return gapPlace{before: items[index]}
}

// placeAfter returns the place after the item at index, in the same section.
func placeAfter(items []*item.Item, index, pins int) gapPlace {
	switch index + 1 {
	case pins:
		return endOfPins
	case len(items):
		return endOfApps
	}
	return gapPlace{before: items[index+1]}
}

func addClass(it *item.Item, class string) {
	if style, err := it.ButtonBox.GetStyleContext(); err == nil {
		style.AddClass(class)
	}
}

func removeClass(it *item.Item, class string) {
	if style, err := it.ButtonBox.GetStyleContext(); err == nil {
		style.RemoveClass(class)
	}
}

func savePinOrder(it *item.Item, appState *state.State) {
	visible := []string{}
	for _, shown := range shownItems(appState) {
		if shown.IsPinned() {
			visible = append(visible, shown.ClassName)
		}
	}
	list := appState.GetPinned()
	*list = mergeOrder(*list, visible)
	it.SavePinned()
}

func (d *drag) horizontal() bool {
	return d.appState.GetLayerctl().GetOrientation() == gtk.ORIENTATION_HORIZONTAL
}

// slot is the place an item takes along the dock.
type slot struct {
	start, end float64
	pinned     bool
}

// slots returns the places of all items, and the index of the dragged one.
func (d *drag) slots() (slots []slot, self int) {
	self = -1
	for i, it := range shownItems(d.appState) {
		a := it.ButtonBox.GetAllocation()
		start, size := a.GetY(), a.GetHeight()
		if d.horizontal() {
			start, size = a.GetX(), a.GetWidth()
		}
		if it == d.item {
			self = i
		}
		slots = append(slots, slot{float64(start), float64(start + size), it.IsPinned()})
	}
	return slots, self
}

// shownItems returns the items in the order they are shown: first the
// pinned ones. The launcher, the trash and the separators are not items.
func shownItems(appState *state.State) []*item.Item {
	byWidget := map[uintptr]*item.Item{}
	for _, it := range appState.GetList().GetMap() {
		byWidget[it.ButtonBox.Native()] = it
	}

	items := []*item.Item{}
	for _, native := range appState.GetSections().Children() {
		if it := byWidget[native]; it != nil {
			items = append(items, it)
		}
	}
	return items
}

// gapIndex returns the index in slots before which the item at self would be
// dropped, or noGap if it would stay as it is.
//
// The item always lands among the pins. A pinned one stops at the last pin; for
// an unpinned one, the area of the other unpinned items is not a target.
func gapIndex(slots []slot, self int, position float64) int {
	if self < 0 {
		return noGap
	}

	lastPin := -1
	index := 0
	reversed := slots[0].start > slots[len(slots)-1].start // right-to-left
	for i, s := range slots {
		if s.pinned {
			lastPin = i
		}
		if center := (s.start + s.end) / 2; (center < position) != reversed {
			index++
		}
	}

	if slots[self].pinned {
		index = min(index, lastPin+1)
		if index == self || index == self+1 {
			return noGap
		}
		return index
	}

	switch {
	case position >= slots[self].start && position <= slots[self].end:
		return noGap // over the ghost: put back
	case lastPin == -1:
		return 0
	case index > lastPin+1:
		return noGap
	}
	return index
}

// distanceFromDock returns how far the point is from the dock, away from the
// screen edge the dock is on.
func distanceFromDock(dock layerinfo.Layer, position string, x, y float64) float64 {
	switch position {
	case "top":
		return y - float64(dock.Y+dock.H)
	case "left":
		return x - float64(dock.X+dock.W)
	case "right":
		return float64(dock.X) - x
	default:
		return float64(dock.Y) - y
	}
}

// mergeOrder applies the visible order to the pinned list. Pins that are not
// shown in the dock keep their place.
func mergeOrder(pinned, visible []string) []string {
	result := make([]string, 0, len(pinned))
	next := 0
	for _, name := range pinned {
		if !slices.Contains(visible, name) {
			result = append(result, name)
			continue
		}
		if next < len(visible) { // otherwise a duplicate entry
			result = append(result, visible[next])
			next++
		}
	}
	return result
}

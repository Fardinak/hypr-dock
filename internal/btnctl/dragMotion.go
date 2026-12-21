package btnctl

import (
	"math"
	"slices"
	"time"

	"github.com/gotk3/gotk3/gtk"
)

const (
	// Everything approaches its target exponentially: it can change direction at
	// any moment without a jump. This is the time to cover about 2/3 of the way.
	dragEase = 55 * time.Millisecond

	// a phase never takes longer, whatever happens
	dragPhaseLimit = 600 * time.Millisecond

	liftedScale = 1.12

	// when an animation counts as done
	onePixel    = 1.0
	closeEnough = 0.02
)

// iconLook is how the dragged icon is drawn.
type iconLook struct {
	x, y  float64 // top left corner, global
	scale float64
	alpha float64
	label float64 // opacity of the "Unpin" label
}

// step advances the animation.
func (d *drag) step(elapsed time.Duration) {
	if activeDrag != d {
		return
	}

	d.frames++
	ease := 1 - math.Exp(-float64(elapsed)/float64(dragEase))
	if !animationsEnabled() {
		ease = 1
	}
	late := time.Since(d.phaseStarted) > dragPhaseLimit

	switch d.phase {
	case dragging:
		d.stepGaps(ease)

		scale, alpha, label := liftedScale, 1.0, 0.0
		if d.unpin {
			scale, alpha, label = 1, 0.55, 1
		}
		approach(&d.offsetX, 0, ease, onePixel)
		approach(&d.offsetY, 0, ease, onePixel)
		approach(&d.icon.scale, scale, ease, closeEnough)
		approach(&d.icon.alpha, alpha, ease, closeEnough)
		approach(&d.icon.label, label, ease, closeEnough)
		d.render()

	case landing:
		done := d.stepGaps(ease)

		if d.unpin { // vanish where it was dropped
			done = approach(&d.icon.scale, 0.4, ease, closeEnough) && done
			done = approach(&d.icon.alpha, 0, ease, closeEnough) && done
			approach(&d.icon.label, 0, ease, closeEnough)
			done = approach(&d.shown, 0, ease, closeEnough) && done
			d.item.ButtonBox.SetOpacity(d.shown)
		} else {
			x, y := d.iconPlace(d.gap)
			done = approach(&d.icon.x, x, ease, onePixel) && done
			done = approach(&d.icon.y, y, ease, onePixel) && done
			done = approach(&d.icon.scale, 1, ease, closeEnough) && done
			approach(&d.icon.alpha, 1, ease, closeEnough)
			approach(&d.icon.label, 0, ease, closeEnough)
		}
		d.render()

		if done || late {
			d.enter(closing)
			d.land()
		}

	case closing:
		// The dock and the icon are different windows. Let the dock show the
		// item first, or it would blink.
		if d.frames < 3 {
			return
		}
		d.icon.alpha, d.icon.label = 0, 0
		d.render()
		done := approach(&d.shown, 1, ease, closeEnough)
		d.item.ButtonBox.SetOpacity(d.shown)
		if done = d.stepGaps(ease) && done; done || late {
			d.finish()
		}
	}
}

// approach moves value towards target, and reports whether it is as good as
// there: within tolerance.
func approach(value *float64, target, ease, tolerance float64) bool {
	*value += (target - *value) * ease
	if math.Abs(target-*value) < tolerance/4 {
		*value = target
	}
	return math.Abs(target-*value) < tolerance
}

func (d *drag) stepGaps(ease float64) bool {
	if d.gap {
		d.gaps[d.gapAt] += 0 // make sure it exists
	}

	done := true
	for at, size := range d.gaps {
		target := 0.0
		if d.gap && at == d.gapAt {
			target = 1
		}
		done = approach(&size, target, ease, closeEnough) && done
		d.gaps[at] = size
	}
	d.applyGaps()
	return done
}

// applyGaps turns the gaps into margins of the widgets next to them.
func (d *drag) applyGaps() {
	items := shownItems(d.appState)
	pins := pinnedCount(items)

	// in the order they are shown
	sizes := make([]float64, 0, len(items)+2)
	for _, it := range items[:pins] {
		sizes = append(sizes, d.gaps[gapPlace{before: it}])
	}
	sizes = append(sizes, d.gaps[endOfPins])
	for _, it := range items[pins:] {
		sizes = append(sizes, d.gaps[gapPlace{before: it}])
	}
	sizes = append(sizes, d.gaps[endOfApps])
	margins := gapMargins(sizes, d.place)

	starts, ends := make([]int, len(items)), make([]int, len(items))
	copy(starts, margins[:pins])
	copy(starts[pins:], margins[pins+1:])

	separator, separated := d.appState.GetSections().PinnedEnd()
	beforeSeparator := 0
	switch {
	case pins > 0:
		ends[pins-1] += margins[pins]
	case separated:
		beforeSeparator = margins[pins]
	case len(items) > 0:
		starts[0] += margins[pins]
	}
	if len(items) > 0 {
		ends[len(items)-1] += margins[len(margins)-1]
	}

	for i, it := range items {
		setMargins(it.ButtonBox.ToWidget(), d.horizontal(), starts[i], ends[i])
	}
	setMargins(separator, d.horizontal(), beforeSeparator, 0)
}

func setMargins(widget *gtk.Widget, horizontal bool, start, end int) {
	if horizontal {
		widget.SetMarginStart(start)
		widget.SetMarginEnd(end)
	} else {
		widget.SetMarginTop(start)
		widget.SetMarginBottom(end)
	}
}

// gapMargins converts gap sizes to px. The rounding is spread so that the sum
// is exact: when one gap closes as another opens, the dock keeps its length.
func gapMargins(sizes []float64, place int) []int {
	margins := make([]int, len(sizes))
	sum, used := 0.0, 0
	for i, size := range sizes {
		sum += size * float64(place)
		margins[i] = int(math.Round(sum)) - used
		used += margins[i]
	}
	return margins
}

// iconPlace returns the global position of the icon in the dock: in the gap, or
// in the current place of the item.
func (d *drag) iconPlace(inGap bool) (x, y float64) {
	size := d.appState.GetSettings().IconSize
	button := d.item.Button.GetAllocation()
	x = float64(button.GetX() + (button.GetWidth()-size)/2)
	y = float64(button.GetY() + (button.GetHeight()-size)/2)

	if inGap {
		if start, ok := d.gapStart(); ok {
			along := start + float64((d.itemSize()-size)/2)
			if d.horizontal() {
				x = along
			} else {
				y = along
			}
		}
	}

	if d.horizontal() {
		return x + d.origin(), y + float64(d.dock.Y)
	}
	return x + float64(d.dock.X), y + d.origin()
}

// gapStart returns where the item will start in the gap, in the dock window.
func (d *drag) gapStart() (float64, bool) {
	items := shownItems(d.appState)
	slots, _ := d.slots()
	pins := pinnedCount(items)
	spacing := float64(d.appState.GetSettings().Spacing)

	switch {
	case len(items) == 0:
		return 0, false
	case d.gapAt == endOfApps:
		return slots[len(slots)-1].end + spacing, true
	case d.gapAt == endOfPins && pins > 0:
		return slots[pins-1].end + spacing, true
	case d.gapAt == endOfPins:
		next := slots[0].start
		if separator, separated := d.appState.GetSections().PinnedEnd(); separated {
			a := separator.GetAllocation()
			next = float64(a.GetY())
			if d.horizontal() {
				next = float64(a.GetX())
			}
		}
		return next - float64(d.place), true
	}

	index := slices.Index(items, d.gapAt.before)
	if index == -1 {
		return 0, false
	}
	return slots[index].start - float64(d.place), true
}

// render draws the icon at the pointer, or on its way to its place.
func (d *drag) render() {
	if !d.seen {
		return
	}
	if d.phase == dragging {
		half := float64(d.appState.GetSettings().IconSize) / 2
		d.icon.x = d.pointerX - half + d.offsetX
		d.icon.y = d.pointerY - half + d.offsetY
	}
	d.overlay.render(d.icon)
}

func animationsEnabled() bool {
	settings, err := gtk.SettingsGetDefault()
	if err != nil {
		return true
	}
	enabled, err := settings.GetProperty("gtk-enable-animations")
	if err != nil {
		return true
	}
	on, ok := enabled.(bool)
	return !ok || on
}

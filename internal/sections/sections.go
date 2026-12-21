// Package sections arranges the dock:
//
//	launcher, pinned apps | running unpinned apps | trash
package sections

import (
	"github.com/gotk3/gotk3/gtk"
)

const separatorName = "dock-separator"

// DefaultStyle keeps the separators usable in themes that don't style them
const DefaultStyle = `
#dock-separator { background-color: alpha(currentColor, 0.25); }
#dock-separator.vertical { min-width: 1px; margin: 8px 2px; }
#dock-separator.horizontal { min-height: 1px; margin: 2px 8px; }
`

type Sections struct {
	box *gtk.Box

	// The separators are always in the box and mark where the sections end.
	// They are hidden when there is nothing to separate
	pinnedEnd  *gtk.Separator
	runningEnd *gtk.Separator

	hasTrash bool
}

// New arranges the dock in box. launcher and trash can be nil
func New(box *gtk.Box, launcher, trash *gtk.Box) (*Sections, error) {
	pinnedEnd, err := newSeparator(box.GetOrientation())
	if err != nil {
		return nil, err
	}

	runningEnd, err := newSeparator(box.GetOrientation())
	if err != nil {
		return nil, err
	}

	if launcher != nil {
		box.Add(launcher)
	}
	box.Add(pinnedEnd)
	box.Add(runningEnd)
	if trash != nil {
		box.Add(trash)
	}

	s := &Sections{
		box:        box,
		pinnedEnd:  pinnedEnd,
		runningEnd: runningEnd,
		hasTrash:   trash != nil,
	}
	s.Refresh()

	return s, nil
}

// Place puts an app at the end of its section, adding it to the dock if needed
func (s *Sections) Place(app *gtk.Box, pinned bool) {
	if parent, err := app.GetParent(); err != nil || parent == nil {
		s.box.Add(app)
	}

	end := s.runningEnd
	if pinned {
		end = s.pinnedEnd
	}

	s.box.ReorderChild(app, s.position(end.Native(), app))
	s.Refresh()
}

// MovePin puts a pinned app before another one, or after the last pin if before is nil
func (s *Sections) MovePin(app, before *gtk.Box) {
	if before == nil {
		s.Place(app, true)
		return
	}

	s.box.ReorderChild(app, s.position(before.Native(), app))
}

// PinnedEnd returns the separator after the pinned apps, and whether it is shown
func (s *Sections) PinnedEnd() (*gtk.Widget, bool) {
	return s.pinnedEnd.ToWidget(), s.pinnedEnd.GetVisible()
}

// Children returns the native pointers of everything in the dock, in order
func (s *Sections) Children() []uintptr {
	children := []uintptr{}
	s.box.GetChildren().Foreach(func(child interface{}) {
		if widget, ok := child.(gtk.IWidget); ok {
			children = append(children, widget.ToWidget().Native())
		}
	})

	return children
}

// Refresh shows only the separators that have something to separate.
// Call it after removing an app
func (s *Sections) Refresh() {
	pinnedEnd := s.position(s.pinnedEnd.Native(), nil)
	runningEnd := s.position(s.runningEnd.Native(), nil)

	first, second := visibleSeparators(pinnedEnd, runningEnd-pinnedEnd-1, s.hasTrash)
	s.pinnedEnd.SetVisible(first)
	s.runningEnd.SetVisible(second)
}

// position returns the index of the child, not counting the skipped one
func (s *Sections) position(child uintptr, skip *gtk.Box) int {
	position := 0
	for _, native := range s.Children() {
		if native == child {
			break
		}
		if skip == nil || native != skip.Native() {
			position++
		}
	}

	return position
}

// visibleSeparators takes the number of items before the first separator
// (launcher and pinned apps) and between the two (running unpinned apps)
func visibleSeparators(before, running int, trash bool) (first, second bool) {
	first = before > 0 && running > 0
	second = trash && before+running > 0

	return first, second
}

func newSeparator(boxOrientation gtk.Orientation) (*gtk.Separator, error) {
	orientation := gtk.ORIENTATION_VERTICAL
	if boxOrientation == gtk.ORIENTATION_VERTICAL {
		orientation = gtk.ORIENTATION_HORIZONTAL
	}

	separator, err := gtk.SeparatorNew(orientation)
	if err != nil {
		return nil, err
	}

	separator.SetName(separatorName)
	// The dock calls ShowAll on the window, which must not reveal hidden separators
	separator.SetNoShowAll(true)

	return separator, nil
}

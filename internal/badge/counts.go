package badge

import (
	"slices"
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"
)

const maxShown = 99

// Counts holds the counters apps have announced. It is not safe for concurrent use
type Counts struct {
	// Entries of each app, the most recently updated one is last
	apps map[string][]entry
}

type entry struct {
	sender  string
	count   int64
	visible bool
}

func NewCounts() *Counts {
	return &Counts{apps: make(map[string][]entry)}
}

// Get returns the count to show for the app, 0 if there is nothing to show
func (c *Counts) Get(appID string) int64 {
	entries := c.apps[appID]
	if len(entries) == 0 {
		return 0
	}

	last := entries[len(entries)-1]
	if !last.visible {
		return 0
	}
	return max(last.count, 0)
}

// Update merges the announced properties into the entry of the sender.
// Properties that are not announced keep their values
func (c *Counts) Update(sender string, appID string, properties map[string]dbus.Variant) {
	entries := c.apps[appID]
	current := entry{sender: sender}

	index := slices.IndexFunc(entries, func(e entry) bool { return e.sender == sender })
	if index >= 0 {
		current = entries[index]
		entries = slices.Delete(entries, index, index+1)
	}

	if count, ok := toInt64(properties["count"].Value()); ok {
		current.count = count
	}
	if visible, ok := properties["count-visible"].Value().(bool); ok {
		current.visible = visible
	}

	c.apps[appID] = append(entries, current)
}

// RemoveSender forgets everything the sender has announced and returns the affected apps
func (c *Counts) RemoveSender(sender string) []string {
	var affected []string

	for appID, entries := range c.apps {
		rest := slices.DeleteFunc(entries, func(e entry) bool { return e.sender == sender })
		if len(rest) == len(entries) {
			continue
		}

		affected = append(affected, appID)
		if len(rest) == 0 {
			delete(c.apps, appID)
		} else {
			c.apps[appID] = rest
		}
	}

	return affected
}

// Text returns the label of a badge, empty if there is nothing to show
func Text(count int64) string {
	switch {
	case count <= 0:
		return ""
	case count > maxShown:
		return strconv.Itoa(maxShown) + "+"
	default:
		return strconv.FormatInt(count, 10)
	}
}

// ParseAppURI returns "org.app" for "application://org.app.desktop"
func ParseAppURI(uri string) (string, bool) {
	file, ok := strings.CutPrefix(uri, "application://")
	if !ok {
		return "", false
	}

	appID := strings.TrimSuffix(file, ".desktop")
	return appID, appID != ""
}

// The protocol says int64, but some apps send other integer types
func toInt64(value any) (int64, bool) {
	switch v := value.(type) {
	case int64:
		return v, true
	case int32:
		return int64(v), true
	case uint32:
		return int64(v), true
	default:
		return 0, false
	}
}

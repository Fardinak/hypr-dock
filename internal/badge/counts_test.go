package badge

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func props(values map[string]any) map[string]dbus.Variant {
	result := make(map[string]dbus.Variant)
	for key, value := range values {
		result[key] = dbus.MakeVariant(value)
	}
	return result
}

func expect(t *testing.T, c *Counts, appID string, want int64) {
	t.Helper()
	if got := c.Get(appID); got != want {
		t.Errorf("Get(%q) = %d, want %d", appID, got, want)
	}
}

func TestUpdateMergesProperties(t *testing.T) {
	c := NewCounts()
	expect(t, c, "app", 0)

	c.Update(":1.1", "app", props(map[string]any{"count": int64(3)}))
	expect(t, c, "app", 0) // not visible yet

	c.Update(":1.1", "app", props(map[string]any{"count-visible": true}))
	expect(t, c, "app", 3)

	c.Update(":1.1", "app", props(map[string]any{"count": int32(5), "urgent": true}))
	expect(t, c, "app", 5)

	c.Update(":1.1", "app", props(map[string]any{"count": "bad"}))
	expect(t, c, "app", 5)

	c.Update(":1.1", "app", props(map[string]any{"count-visible": false}))
	expect(t, c, "app", 0)

	c.Update(":1.1", "app", props(map[string]any{"count": int64(-1), "count-visible": true}))
	expect(t, c, "app", 0)
}

func TestRemoveSender(t *testing.T) {
	c := NewCounts()
	c.Update(":1.1", "app", props(map[string]any{"count": int64(3), "count-visible": true}))
	c.Update(":1.2", "app", props(map[string]any{"count": int64(7), "count-visible": true}))
	c.Update(":1.2", "other", props(map[string]any{"count": int64(1), "count-visible": true}))
	expect(t, c, "app", 7)

	if got := c.RemoveSender(":1.9"); len(got) != 0 {
		t.Errorf("unknown sender affected %v", got)
	}
	if got := c.RemoveSender(":1.2"); len(got) != 2 {
		t.Errorf("affected %v, want 2 apps", got)
	}
	expect(t, c, "app", 3)
	expect(t, c, "other", 0)
}

func TestText(t *testing.T) {
	for count, want := range map[int64]string{-1: "", 0: "", 1: "1", 99: "99", 100: "99+"} {
		if got := Text(count); got != want {
			t.Errorf("Text(%d) = %q, want %q", count, got, want)
		}
	}
}

func TestParseAppURI(t *testing.T) {
	for uri, want := range map[string]string{
		"application://org.telegram.desktop.desktop": "org.telegram.desktop",
		"application://firefox":                      "firefox",
		"application://.desktop":                     "",
		"file:///app.desktop":                        "",
	} {
		got, ok := ParseAppURI(uri)
		if got != want || ok != (want != "") {
			t.Errorf("ParseAppURI(%q) = %q, %v", uri, got, ok)
		}
	}
}

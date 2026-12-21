package btnctl

import (
	"slices"
	"testing"

	"hypr-dock/internal/item"
)

func TestGapIndex(t *testing.T) {
	// row lays items out 10 px wide with centers at 5, 15, 25...; P is pinned
	row := func(kinds string) []slot {
		slots := []slot{}
		for i, kind := range kinds {
			slots = append(slots, slot{float64(i * 10), float64(i*10 + 10), kind == 'P'})
		}
		return slots
	}
	mirrored := row("PPP")
	slices.Reverse(mirrored)

	tests := []struct {
		name     string
		slots    []slot
		self     int
		position float64
		want     int
	}{
		{"pin on its ghost", row("PPP"), 1, 15, noGap},
		{"pin not past the neighbour", row("PPP"), 0, 14, noGap},
		{"pin past the neighbour", row("PPP"), 0, 16, 2},
		{"pin to the start", row("PPP"), 2, -50, 0},
		{"pin beyond the end", row("PPP"), 0, 500, 3},
		{"pin stops at the last pin", row("PPUU"), 0, 500, 2},
		{"last pin over unpinned", row("PPUU"), 1, 500, noGap},
		{"unpinned on its ghost", row("PPU"), 2, 21, noGap},
		{"unpinned right after the pins", row("PPU"), 2, 19, 2},
		{"unpinned between pins", row("PPU"), 2, 12, 1},
		{"unpinned over other unpinned", row("PPUU"), 3, 27, noGap},
		{"unpinned past everything", row("PPU"), 2, 500, noGap},
		{"first pin, off the ghost", row("UU"), 1, 5, 0},
		{"right to left, to the visual end", mirrored, 0, -50, 3},
		{"unknown item", row("PP"), -1, 5, noGap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gapIndex(tt.slots, tt.self, tt.position); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGapPlaces(t *testing.T) {
	a, b, c, d := &item.Item{}, &item.Item{}, &item.Item{}, &item.Item{}
	items := []*item.Item{a, b, c, d}

	tests := []struct {
		name      string
		got, want gapPlace
	}{
		{"before a pin", placeBefore(items, 1, 2), gapPlace{before: b}},
		{"after the last pin", placeBefore(items, 2, 2), endOfPins},
		{"no pins", placeBefore(items, 0, 0), endOfPins},
		{"next pin", placeAfter(items, 0, 2), gapPlace{before: b}},
		{"last pin leaves before the separator", placeAfter(items, 1, 2), endOfPins},
		{"next unpinned", placeAfter(items, 2, 2), gapPlace{before: d}},
		{"last unpinned", placeAfter(items, 3, 2), endOfApps},
		{"everything is pinned", placeAfter(items, 3, 4), endOfPins},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestMergeOrder(t *testing.T) {
	tests := []struct {
		name                  string
		pinned, visible, want []string
	}{
		{"reorder", []string{"a", "b", "c"}, []string{"c", "a", "b"}, []string{"c", "a", "b"}},
		{"hidden pin keeps its place", []string{"a", "x", "b"}, []string{"b", "a"}, []string{"b", "x", "a"}},
		{"duplicate is dropped", []string{"a", "b", "a"}, []string{"b", "a"}, []string{"b", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mergeOrder(tt.pinned, tt.visible); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGapMarginsKeepLength(t *testing.T) {
	for i := 0; i <= 100; i++ {
		f := float64(i) / 100
		margins := gapMargins([]float64{0, f, 0, 1 - f, 0}, 51)
		sum := 0
		for _, margin := range margins {
			if margin < 0 {
				t.Fatalf("negative margin at %v: %v", f, margins)
			}
			sum += margin
		}
		if sum != 51 {
			t.Fatalf("length changes at %v: %v", f, margins)
		}
	}
}

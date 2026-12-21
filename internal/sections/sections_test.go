package sections

import "testing"

func TestVisibleSeparators(t *testing.T) {
	tests := []struct {
		name            string
		before, running int
		trash           bool
		first, second   bool
	}{
		{"all sections", 3, 2, true, true, true},
		{"nothing unpinned is running", 3, 0, true, false, true},
		{"no trash", 3, 2, false, true, false},
		{"only running and trash", 0, 2, true, false, true},
		{"only trash", 0, 0, true, false, false},
		{"only pinned", 3, 0, false, false, false},
		{"empty", 0, 0, false, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, second := visibleSeparators(tt.before, tt.running, tt.trash)
			if first != tt.first || second != tt.second {
				t.Errorf("got %v, %v, want %v, %v", first, second, tt.first, tt.second)
			}
		})
	}
}

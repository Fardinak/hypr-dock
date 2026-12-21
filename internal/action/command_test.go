package action

import "testing"

func TestResolve(t *testing.T) {
	candidates := []string{"first --flag", "second"}
	only := func(programs ...string) func(string) bool {
		return func(program string) bool {
			for _, p := range programs {
				if p == program {
					return true
				}
			}
			return false
		}
	}

	tests := []struct {
		name       string
		configured string
		installed  func(string) bool
		want       string
	}{
		{"configured wins", "custom arg", only("first"), "custom arg"},
		{"auto keeps arguments", "auto", only("first", "second"), "first --flag"},
		{"auto skips missing", "auto", only("second"), "second"},
		{"empty means auto", "", only("second"), "second"},
		{"nothing installed", "auto", only(), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve(tt.configured, candidates, tt.installed); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

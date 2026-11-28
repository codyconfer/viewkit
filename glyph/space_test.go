package glyph

import "testing"

func TestStarAndRocketVariants(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    Variants
		fn   func() string
		set  func(Set) string
		want map[Mode]string
	}{
		{"star", star, Star, Set.Star, map[Mode]string{ModeNerd: "", ModeUnicode: "✦", ModeNone: "*"}},
		{"rocket", rocket, Rocket, Set.Rocket, map[Mode]string{ModeNerd: "", ModeUnicode: "🚀", ModeNone: ">"}},
	} {
		for mode, want := range tc.want {
			if got := tc.v.stringIn(mode); got != want {
				t.Errorf("%s variant %v = %q, want %q", tc.name, mode, got, want)
			}
			if got := tc.set(SetFor(mode)); got != want {
				t.Errorf("Set.%s variant %v = %q, want %q", tc.name, mode, got, want)
			}
		}
	}
}

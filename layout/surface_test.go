package layout

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSurfaceRenderFillsEachLine(t *testing.T) {
	s := NewSurface(12, nil)
	got := s.Render("one\n\ntwo")
	lines := strings.Split(ansi.Strip(got), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	for i, line := range lines {
		if width := ansi.StringWidth(line); width != 12 {
			t.Errorf("line %d width=%d, want 12: %q", i, width, line)
		}
	}
}

func TestSurfaceGapFillsWidth(t *testing.T) {
	s := NewSurface(9, nil)
	if got := ansi.StringWidth(ansi.Strip(s.Gap())); got != 9 {
		t.Fatalf("gap width=%d, want 9", got)
	}
}

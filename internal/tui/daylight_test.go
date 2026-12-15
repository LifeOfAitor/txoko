package tui

import (
	"strings"
	"testing"

	"github.com/LifeOfAitor/txoko/internal/progress"
)

// TestGrowthDecidesTheSky: in a scene where growth moves the sun, the
// title follows the growth and not the clock, and n jumps half a day.
func TestGrowthDecidesTheSky(t *testing.T) {
	plain := PlainTheme()
	m, _ := send(New(Options{Scene: "car", Growth: 0.2, Now: midnight, Theme: &plain}), size(90, 24))
	if v := m.View().Content; !strings.Contains(v, "· day") {
		t.Errorf("at 20%% it's day, even at midnight:\n%s", v)
	}
	m, _ = send(m, key("n"))
	if v := m.View().Content; m.growth != 0.7 || !strings.Contains(v, "· night") {
		t.Errorf("n should jump to the night, growth is %v:\n%s", m.growth, v)
	}
	if m, _ = send(m, key("n")); m.night() || clamp01(m.growth) > 0.21 {
		t.Errorf("n again goes back to the day, growth is %v", m.growth)
	}

	// With your activity in charge, n can't change how much you've done.
	live := New(Options{Scene: "car", Now: noon, Theme: &plain, Source: func() (progress.Summary, error) { return progress.Summary{}, nil }})
	before := live.growth
	if live, _ = send(live, key("n")); live.growth != before {
		t.Errorf("n changed the activity's growth from %v to %v", before, live.growth)
	}
}

func TestOnceSkyMovesTheSun(t *testing.T) {
	for _, tt := range []struct{ sky, want string }{{"day", "· day"}, {"night", "· night"}, {"", "· night"}} {
		out := once(t, OnceOptions{Scene: "car", Growth: 1, Sky: tt.sky})
		if !strings.Contains(out, tt.want) {
			t.Errorf("--sky %q should show %q:\n%s", tt.sky, tt.want, out)
		}
	}
}

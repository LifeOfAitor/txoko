package tui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/LifeOfAitor/txoko/internal/progress"
)

func once(t *testing.T, o OnceOptions) string {
	t.Helper()
	if o.Now == nil {
		o.Now = noon
	}
	if o.Seed == 0 {
		o.Seed = 42
	}
	if o.MoonPhase == nil {
		o.MoonPhase = &testMoon
	}
	var b bytes.Buffer
	if err := Once(&b, o); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestOnceGolden(t *testing.T) {
	assertGolden(t, "once_plain", once(t, OnceOptions{Growth: 1}))
	assertGolden(t, "once_activity", once(t, OnceOptions{
		Growth: 0.72, Now: midnight, Season: "winter",
		Summary: &progress.Summary{Growth: 0.72, Today: 3, FocusToday: 50, Streak: 5},
	}))
}

func TestOnceInfo(t *testing.T) {
	out := once(t, OnceOptions{Growth: 1, Summary: &progress.Summary{Today: 1, Streak: 2}})
	for _, want := range []string{"txoko · bonsai · autumn · day", "growth ▰▰▰▰▰▰▰▰▰▰ 100%", "today  1 commit", "streak 2 days", "date   Mon 16 Nov"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(once(t, OnceOptions{Growth: 1}), "streak") {
		t.Error("without a summary there should be no activity lines")
	}
	active := once(t, OnceOptions{Growth: 1, Summary: &progress.Summary{Today: 2, ActiveToday: 130}})
	if !strings.Contains(active, "2 commits · 2h10 active") {
		t.Errorf("active time missing:\n%s", active)
	}
	focus := once(t, OnceOptions{Growth: 1, Summary: &progress.Summary{FocusToday: 25}})
	if !strings.Contains(focus, "0 commits · 25 min focus") {
		t.Errorf("focus minutes missing:\n%s", focus)
	}
}

func TestOnceHasNoMoonPhaseLine(t *testing.T) {
	if out := once(t, OnceOptions{Growth: 1}); strings.Contains(out, "moon") || strings.Contains(out, "quarter") {
		t.Errorf("the info panel should not mention the moon phase:\n%s", out)
	}
}

func TestOncePlainHasNoEscapes(t *testing.T) {
	for _, now := range []func() time.Time{noon, midnight} { // nights have dimmed cells
		if out := once(t, OnceOptions{Growth: 1, Now: now}); strings.Contains(out, "\x1b[") {
			t.Error("plain output must not contain ANSI escapes")
		}
	}
	if out := once(t, OnceOptions{Growth: 1, Color: true}); !strings.Contains(out, "\x1b[") {
		t.Error("colored output should contain ANSI escapes")
	}
}

func TestOnceSizeAndDefaults(t *testing.T) {
	small := once(t, OnceOptions{Growth: 1, Width: 20, Height: 8})
	if n := strings.Count(small, "\n"); n != 8 {
		t.Errorf("a 20x8 scene should print 8 lines, got %d", n)
	}
	if n := strings.Count(once(t, OnceOptions{Growth: 1}), "\n"); n != OnceHeight {
		t.Errorf("default size should print %d lines, got %d", OnceHeight, n)
	}
	var b bytes.Buffer
	if err := Once(&b, OnceOptions{Growth: 1}); err != nil || b.Len() == 0 {
		t.Errorf("zero options should still draw: %v", err)
	}
	if !strings.Contains(once(t, OnceOptions{Growth: 1, Scene: "garden"}), "· garden ·") {
		t.Error("scene option ignored")
	}
}

func TestOnceNoTrailingSpaces(t *testing.T) {
	for _, line := range strings.Split(once(t, OnceOptions{Growth: 1}), "\n") {
		if strings.HasSuffix(line, " ") {
			t.Errorf("line has trailing spaces: %q", line)
		}
	}
}

func TestOnceSky(t *testing.T) {
	if !strings.Contains(once(t, OnceOptions{Growth: 1, Sky: "night"}), "· night") {
		t.Error("--sky night should make the splash a night scene at noon")
	}
	if !strings.Contains(once(t, OnceOptions{Growth: 1, Sky: "day", Now: midnight}), "· day") {
		t.Error("--sky day should make the splash a day scene at midnight")
	}
}

func TestOnceArt(t *testing.T) {
	out := once(t, OnceOptions{Growth: 1, Art: true, Width: 30, Height: 10})
	if strings.Contains(out, "txoko") || strings.Contains(out, "growth") {
		t.Errorf("--art should leave the info panel out:\n%s", out)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("a 30x10 scene should print 10 lines, got %d", len(lines))
	}
	for _, l := range lines {
		if n := len([]rune(l)); n != 30 {
			t.Errorf("every line should be 30 cells wide, so text can sit beside it; got %d: %q", n, l)
		}
	}
	panel := once(t, OnceOptions{Growth: 1, Width: 30, Height: 10})
	if !strings.HasPrefix(panel, strings.TrimRight(lines[0], " ")) {
		t.Error("--art should draw the same scene as the default splash")
	}
}

func TestOnceFrames(t *testing.T) {
	// Winter at night: snow falls and stars twinkle, so frames must differ.
	o := OnceOptions{Growth: 1, Art: true, Season: "winter", Now: midnight, Frames: 12}
	frames := strings.Split(once(t, o), FrameSeparator)
	if len(frames) != 12 {
		t.Fatalf("want 12 frames, got %d", len(frames))
	}
	distinct := map[string]bool{}
	for i, f := range frames {
		if n := strings.Count(f, "\n"); n != OnceHeight {
			t.Errorf("frame %d: want %d lines, got %d", i, OnceHeight, n)
		}
		distinct[f] = true
	}
	if len(distinct) < 2 {
		t.Error("the frames should animate, but they are all the same")
	}

	// Frame 0 is the still splash: --frames only adds what comes after it.
	o.Frames = 1
	if still := once(t, o); still != frames[0] {
		t.Errorf("the first frame should match the still splash:\n%s\nvs\n%s", still, frames[0])
	}
}

func TestOnceFramesWithPanel(t *testing.T) {
	frames := strings.Split(once(t, OnceOptions{Growth: 1, Frames: 3}), FrameSeparator)
	if len(frames) != 3 {
		t.Fatalf("want 3 frames, got %d", len(frames))
	}
	for i, f := range frames {
		if !strings.Contains(f, "txoko · bonsai") {
			t.Errorf("frame %d lost its info panel:\n%s", i, f)
		}
	}
	if n := strings.Count(once(t, OnceOptions{Growth: 1, Frames: MaxFrames + 50}), FrameSeparator); n != MaxFrames-1 {
		t.Errorf("frames should be capped at %d, got %d", MaxFrames, n+1)
	}
}

package cli

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/LifeOfAitor/txoko/internal/store"
)

func TestOnceFlag(t *testing.T) {
	calls := fakeTUI(t, nil)
	code, stdout, stderr := run("--once", "--seed", "3")
	if code != ExitOK || len(*calls) != 0 {
		t.Fatalf("--once should print and exit without the live UI: exit %d %s", code, stderr)
	}
	if !strings.Contains(stdout, "txoko · bonsai") || !strings.Contains(stdout, "100%") {
		t.Errorf("--once output:\n%s", stdout)
	}
	if strings.Contains(stdout, "\x1b[") {
		t.Error("output to a non-terminal must be plain")
	}
}

func TestOnceGrowthAndWork(t *testing.T) {
	freshDB(t)
	if _, stdout, _ := run("--once", "--growth", "0.3"); !strings.Contains(stdout, " 30%") {
		t.Errorf("--growth should apply to --once:\n%s", stdout)
	}
	_, stdout, _ := run("--once", "--work")
	if !strings.Contains(stdout, "streak") || !strings.Contains(stdout, " 0%") {
		t.Errorf("--once --work should show activity:\n%s", stdout)
	}
}

func TestOnceSize(t *testing.T) {
	_, stdout, _ := run("--once", "--size", "20x8")
	if n := strings.Count(stdout, "\n"); n != 8 {
		t.Errorf("--size 20x8 should print 8 lines, got %d", n)
	}
	for _, tt := range []struct{ args []string }{
		{[]string{"--once", "--size", "big"}},
		{[]string{"--once", "--size", "5x5"}},
		{[]string{"--once", "--size", "40x"}},
		{[]string{"--size", "40x16"}},
		{[]string{"--once", "--pomodoro", "25"}},
	} {
		fakeTUI(t, nil)
		if code, _, _ := run(tt.args...); code != ExitUsage {
			t.Errorf("%v: exit %d, want usage error", tt.args, code)
		}
	}
}

func TestOnceWorkFailsWithoutStore(t *testing.T) {
	t.Setenv("TXOKO_DB", "/dev/null/txoko.db")
	if code, _, _ := run("--once", "--work"); code != ExitError {
		t.Errorf("exit %d, want %d", code, ExitError)
	}
}

func TestColorOutput(t *testing.T) {
	if colorOutput(io.Discard) {
		t.Error("a non-file writer is never colored")
	}
	orig := colorOutput
	colorOutput = func(io.Writer) bool { return true }
	t.Cleanup(func() { colorOutput = orig })
	if _, stdout, _ := run("--once"); !strings.Contains(stdout, "\x1b[") {
		t.Error("a terminal should get colors")
	}
}

func TestSceneSizeString(t *testing.T) {
	s := sceneSize{40, 16}
	if s.String() != "40x16" {
		t.Errorf("String() = %q", s.String())
	}
	_ = time.Now
}

func TestSkyFlag(t *testing.T) {
	calls := fakeTUI(t, nil)
	if code, _, _ := run("--sky", "night"); code != ExitOK || (*calls)[0].Sky != "night" {
		t.Errorf("--sky night: exit %d", code)
	}
	if _, stdout, _ := run("--once", "--sky", "night"); !strings.Contains(stdout, "· night") {
		t.Errorf("--once --sky night:\n%s", stdout)
	}
	if code, _, stderr := run("--sky", "dusk"); code != ExitUsage || !strings.Contains(stderr, "day or night") {
		t.Errorf("--sky dusk: exit %d %q", code, stderr)
	}
}

func TestOnceArtAndFrames(t *testing.T) {
	_, stdout, _ := run("--once", "--art", "--size", "20x8")
	if strings.Contains(stdout, "txoko") {
		t.Errorf("--art should print only the scene:\n%s", stdout)
	}
	for _, l := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
		if n := len([]rune(l)); n != 20 {
			t.Errorf("--art lines should all be 20 cells wide, got %d: %q", n, l)
		}
	}
	_, stdout, _ = run("--once", "--art", "--frames", "5", "--season", "winter", "--sky", "night")
	if n := strings.Count(stdout, "\f"); n != 4 {
		t.Errorf("--frames 5 should print 5 frames (4 separators), got %d", n+1)
	}
	for _, tt := range []struct{ args []string }{
		{[]string{"--art"}},
		{[]string{"--frames", "3"}},
		{[]string{"--once", "--frames", "0"}},
		{[]string{"--once", "--frames", "1001"}},
		{[]string{"--once", "--frames", "many"}},
	} {
		fakeTUI(t, nil)
		if code, _, _ := run(tt.args...); code != ExitUsage {
			t.Errorf("%v: exit %d, want usage error", tt.args, code)
		}
	}
}

// TestWorkInTheCarScene: --once and snap show today's work there, so with
// nothing done yet it's dawn, however good the last weeks were.
func TestWorkInTheCarScene(t *testing.T) {
	freshDB(t)
	st, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	for i := range 60 {
		e := store.Event{Kind: store.KindCommit, Repo: "r", Ref: string(rune('A' + i)), At: now().AddDate(0, 0, -2)}
		if _, err := st.Add(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
	_ = st.Close()
	if _, out, _ := run("--once", "--work", "--scene", "car"); !strings.Contains(out, "· day") || !strings.Contains(out, "0%") {
		t.Errorf("it should be dawn:\n%s", out)
	}
	if _, out, _ := run("snap", "-o", "-", "--work", "--scene", "car"); !strings.Contains(out, "· day") {
		t.Error("the picture should show the dawn too")
	}
	if _, out, _ := run("--once", "--work", "--scene", "bonsai"); strings.Contains(out, " 0%") {
		t.Errorf("the bonsai shows the last weeks:\n%s", out)
	}
}

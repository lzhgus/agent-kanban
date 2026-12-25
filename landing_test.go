package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Sample the straight left edge, clear of the card's usual hairline.
func cardPixel(t *testing.T, tt *ui.Tester, title string, inset int) ui.Color {
	t.Helper()
	r := rectOf(t, tt, title)
	p := tt.Image().RGBAAt(int(r.X)+inset, int(r.Y+r.H/2))
	return ui.RGB(p.R, p.G, p.B)
}

func checkEdge(t *testing.T, tt *ui.Tester, title string, want ui.Color) {
	t.Helper()
	if got := cardPixel(t, tt, title, 2); got != want {
		t.Fatalf("%s edge = %v, want %v", title, got, want)
	}
}

func checkRest(t *testing.T, tt *ui.Tester, frames *int) {
	t.Helper()
	if tt.FramePending() {
		t.Fatal("frame still pending after landing")
	}
	before := *frames
	tt.Advance(4 * time.Second)
	if tt.FramePending() || *frames != before {
		t.Fatalf("board still drawing: %d extra frames, pending %v", *frames-before, tt.FramePending())
	}
}

func TestLandingAfterTurn(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Build", Status: Running}
	b.Tasks = []*Task{task, {ID: 2, Title: "Next", Status: Review}}
	var frames int
	tt := ui.NewTester(func(c *ui.Context) { frames++; b.view(c) }, 1280, 560)
	b.now = tt.Now
	b.finish(task, result{Text: "Ready"}, nil, time.Second, Todo, turnOpts{}, turnGit{}, *task)
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.brand)
	first, next := rectOf(t, tt, task.Title), rectOf(t, tt, "Next")
	tt.Advance(450 * time.Millisecond)
	if got := cardPixel(t, tt, task.Title, 2); got == lightPalette.brand || got == lightPalette.card {
		t.Fatal("expected a fading outline")
	}
	tt.Advance(470 * time.Millisecond)
	checkEdge(t, tt, task.Title, lightPalette.card)
	if first != rectOf(t, tt, task.Title) || next != rectOf(t, tt, "Next") {
		t.Fatal("outline changed card layout")
	}
	checkRest(t, tt, &frames)

	hover(t, tt, task.Title)
	clickBoard(t, tt, "Mark done")
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.brand)
}

func TestLandingSession(t *testing.T) {
	b := newBoard("")
	s := Session{ID: "a", Agent: "codex", Title: "Outside", Updated: time.Now()}
	scan := func(s Session) { b.setSessions([]*Session{&s}) }
	scan(s)
	tt := ui.NewTester(b.view, 1280, 560)
	scan(s)
	tt.Frame()
	checkEdge(t, tt, s.Title, lightPalette.card)
	s.Failed = "Exit 1"
	scan(s)
	tt.Frame()
	checkEdge(t, tt, s.Title, lightPalette.red)
	tt.Advance(600 * time.Millisecond)
	scan(s)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() || cardPixel(t, tt, s.Title, 2) == lightPalette.red {
		t.Fatal("scan restarted the cue")
	}
	b.setSessions(nil)
	tt.Frame()
	s.Failed = ""
	scan(s)
	tt.Frame()
	checkEdge(t, tt, s.Title, lightPalette.card)
}

func TestLandingUnchangedColumn(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Status: Queued}
	b.Tasks, b.queue = []*Task{task}, []*Task{task}
	tt := ui.NewTester(b.view, 1280, 560)
	checkEdge(t, tt, task.Title, lightPalette.card)
	b.queue, task.Status = nil, Running
	b.Tasks = append(b.Tasks, &Task{ID: 2, Title: "New", Status: Confirm})
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.card)
	checkEdge(t, tt, "New", lightPalette.card)
	task.Runs++
	task.Since = tt.Now()
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.card)
	b.search = "hidden"
	tt.Frame()
	b.clearFilters()
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.card)
	checkEdge(t, tt, "New", lightPalette.card)
}

func TestLandingWhileHidden(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Status: Review, Since: time.Now().Add(-48 * time.Hour)}
	b.Tasks = []*Task{task}
	b.search = "hidden"
	tt := ui.NewTester(b.view, 1280, 560)
	task.Status, b.DoneWindow = Done, "24h"
	tt.Frame()
	tt.Advance(time.Second)
	b.clearFilters()
	tt.Frame()
	b.DoneWindow = "All"
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.card)

	b.setCollapsed(Review, true)
	task.Status = Review
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	b.setCollapsed(Review, false)
	tt.Frame()
	if got := cardPixel(t, tt, task.Title, 2); got == lightPalette.brand || got == lightPalette.card {
		t.Fatal("expected to resume halfway through the fade")
	}
}

func TestLandingDropAndMenu(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Status: Todo}
	s := &Session{ID: "s", Agent: "codex", Title: "Outside", Updated: time.Now()}
	b.Tasks = []*Task{task}
	b.setSessions([]*Session{s})
	tt := ui.NewTester(b.view, 1280, 560)
	drop := func(title, column string) {
		from, to := rectOf(t, tt, title), rectOf(t, tt, column)
		tt.Press(from.X+10, from.Y+10)
		tt.Move(to.X+10, to.Y+300)
		tt.Release(to.X+10, to.Y+300)
		tt.Frame()
	}
	for _, title := range []string{task.Title, s.Title} {
		drop(title, "Done")
		checkEdge(t, tt, title, lightPalette.card)
	}
	if task.Status != Done || b.sessionStatus(s) != Done {
		t.Fatal("drop missed")
	}
	choose(t, tt, task.Title, "Move to", string(Review))
	tt.Frame()
	checkEdge(t, tt, task.Title, lightPalette.brand)

	// The missing agent sends it straight to Failed, away from the drop.
	drop(task.Title, "Running")
	checkEdge(t, tt, task.Title, lightPalette.red)
}

func TestLandingWaiting(t *testing.T) {
	b := newBoard("")
	plan := &Task{ID: 1, Title: "Plan it", Status: Running}
	ask := &Task{ID: 2, Title: "Ask", Status: Review}
	b.Tasks = []*Task{plan, ask}
	var frames int
	tt := ui.NewTester(func(c *ui.Context) { frames++; b.view(c) }, 1280, 560)
	plan.Status = Confirm
	ask.Question = &Question{Text: "Which branch?"}
	tt.Frame()
	for range 2 {
		for _, task := range b.Tasks {
			checkEdge(t, tt, task.Title, lightPalette.amber)
		}
		tt.Advance(1200 * time.Millisecond)
		for _, task := range b.Tasks {
			if got := cardPixel(t, tt, task.Title, 2); got.B < 220 {
				t.Fatalf("%s did not fade: %v", task.Title, got)
			}
		}
		tt.Advance(220 * time.Millisecond)
	}
	for _, task := range b.Tasks {
		checkEdge(t, tt, task.Title, lightPalette.card)
	}
	checkRest(t, tt, &frames)
}

func TestLandingReduceMotionAndRestart(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Status: Todo}
	b.Tasks, b.selected = []*Task{task}, task
	tt := ui.NewTester(b.view, 1500, 560)
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	task.Status = Confirm
	tt.Frame()
	checkEdge(t, tt, task.Title, darkPalette.amber)
	tt.Advance(2790 * time.Millisecond)
	checkEdge(t, tt, task.Title, darkPalette.amber)
	task.Status = Failed
	tt.Frame()
	checkEdge(t, tt, task.Title, darkPalette.red)
	if cardPixel(t, tt, task.Title, 1) != darkPalette.brand {
		t.Fatal("outline hid the selection")
	}
	tt.Advance(890 * time.Millisecond)
	checkEdge(t, tt, task.Title, darkPalette.red)
	if tt.FramePending() {
		t.Fatal("static outline is animating")
	}
	tt.Advance(20 * time.Millisecond)
	if cardPixel(t, tt, task.Title, 2) == darkPalette.red || cardPixel(t, tt, task.Title, 1) != darkPalette.brand {
		t.Fatal("expected only the selection after landing")
	}
}

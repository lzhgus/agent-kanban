package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func rectOf(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q: %q", label, tt.Texts())
	}
	return r
}

func hover(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r := rectOf(t, tt, label)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
}

func choose(t *testing.T, tt *ui.Tester, title string, path ...string) {
	t.Helper()
	if err := tt.RightClick(title); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(path...); err != nil {
		t.Fatal(err)
	}
}

func checkHoverLayout(t *testing.T, item boardItem, status Status, title string) {
	t.Helper()
	b := newBoard("")
	next := &Task{Title: "Next card", Status: status}
	list := column{status: status, items: []boardItem{item, {task: next}}}
	tt := ui.NewTester(func(c *ui.Context) {
		cards := b.columnView(c, lightPalette, list, 224)
		// Find the title text separately from its identically labeled card.
		cards[0].Label("First card")
	}, 224, 560)
	before, below := rectOf(t, tt, title), rectOf(t, tt, next.Title)
	hover(t, tt, "First card")
	tt.Advance(time.Second)
	if rectOf(t, tt, title) != before || rectOf(t, tt, next.Title) != below {
		t.Errorf("%s: hovering %q moved its title or the following card", status, title)
	}
}

func TestCardActions(t *testing.T) {
	for _, tc := range []struct {
		status         Status
		plan, question bool
		action         string
	}{
		{Todo, false, false, "Run"}, {Running, false, false, "Stop"}, {Queued, false, false, "Cancel"},
		{Running, false, true, "Stop"}, {Queued, false, true, "Cancel"},
		{Confirm, true, false, "Confirm plan"}, {Confirm, false, false, ""}, {Confirm, true, true, ""},
		{Review, false, true, ""}, {Review, false, false, "Mark done"}, {Done, false, false, ""}, {Failed, false, false, ""},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			b := newBoard("")
			task := &Task{ID: 1, Title: "Work", Agent: "claude", Status: tc.status, Dir: "/x/app"}
			b.Tasks = []*Task{task}
			if tc.status == Queued {
				b.queue = b.Tasks
			}
			if tc.plan {
				task.Plans = []string{"plan"}
			}
			if tc.question {
				task.Question = &Question{Text: "Which database?"}
				task.Since = time.Unix(1700000000, 0)
			}
			col := tc.status
			switch col {
			case Confirm:
				col = Review
			case Queued:
				col = Running
			}
			checkHoverLayout(t, boardItem{task: task}, col, task.Title)
			tt := ui.NewTester(b.view, 1440, 880)
			hover(t, tt, task.Title)
			if err := tt.RightClick(task.Title); err != nil {
				t.Fatal(err)
			}
			menu := tt.Menu()
			for _, label := range []string{"Run", "Stop", "Cancel", "Confirm plan", "Mark done", "Dismiss", "Continue on the board"} {
				_, onCard := tt.Find(label)
				if onCard != (label == tc.action) || slices.Contains(menu, label) != (label == tc.action) {
					t.Errorf("%q on card %v, menu %q, want %q", label, onCard, menu, tc.action)
				}
			}
			if !slices.Contains(menu, "Open") || !slices.Contains(menu, "Mark as unread") || slices.Contains(menu, "Move to") == started(task) {
				t.Errorf("task menu: %q", menu)
			}
			for _, absent := range []string{"Delete", "Merge into main", "Open PR", "Update PR"} {
				if slices.Contains(menu, absent) {
					t.Errorf("unexpected %s", absent)
				}
			}
			if tc.question {
				want := tc.status != Running && tc.status != Queued
				if tt.HasText(task.Question.Text) != want || tt.HasText("waiting ") != want {
					t.Errorf("question and waiting time: want %v, got %q", want, tt.Texts())
				}
			}
		})
	}
}

func TestCardStartOver(t *testing.T) {
	b := newBoard("")
	task := &Task{Title: "Work", Status: Todo, Runs: 1}
	b.Tasks = []*Task{task}
	tt := ui.NewTester(b.view, 1440, 880)
	hover(t, tt, task.Title)
	if err := tt.RightClick(task.Title); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Start over", "Run"} {
		want := label == "Start over"
		if _, shown := tt.Find(label); shown != want || slices.Contains(tt.Menu(), label) != want {
			t.Errorf("%q on card %v, menu %q", label, shown, tt.Menu())
		}
	}
}

func TestCardSessions(t *testing.T) {
	for _, tc := range []struct {
		agent           string
		status          Status
		dismiss, resume bool
	}{
		{"claude", Running, false, false}, {"claude", Review, true, true}, {"claude", Done, false, true},
		{"codex", Review, true, false}, {"codex", Done, false, false}, {"codex", Failed, true, false},
	} {
		b := newBoard("")
		s := &Session{ID: "s", Agent: tc.agent, Title: "Outside", Dir: "/work", Working: tc.status == Running}
		b.sessions = []*Session{s}
		b.moveSession(s, tc.status)
		if tc.status == Failed {
			s.Failed = "broken"
		}
		checkHoverLayout(t, boardItem{session: s}, tc.status, s.Title)
		tt := ui.NewTester(b.view, 1440, 880)
		hover(t, tt, s.Title)
		if err := tt.RightClick(s.Title); err != nil {
			t.Fatal(err)
		}
		menu := tt.Menu()
		for label, want := range map[string]bool{"Dismiss": tc.dismiss, "Continue on the board": tc.resume, "Mark as unread": false, "Move to": false, "Delete": false} {
			_, onCard := tt.Find(label)
			if onCard != want || slices.Contains(menu, label) != want {
				t.Errorf("%+v: %s on card %v, menu %q", tc, label, onCard, menu)
			}
		}
		tt.CloseMenu()
		if tc.dismiss {
			clickBoard(t, tt, "Dismiss")
			if b.selectedSession != "" || b.sessionStatus(s) != Done {
				t.Error("Dismiss opened or left the session")
			}
		}
	}
}

func TestCardContinueOpensTask(t *testing.T) {
	for _, via := range []string{"button", "menu", "detail"} {
		t.Run(via, func(t *testing.T) {
			b := newBoard("")
			s := &Session{ID: "s", Agent: "claude", Title: "Outside", Dir: "/work"}
			b.sessions = []*Session{s}
			b.moveSession(s, Review)
			tt := ui.NewTester(b.view, 1440, 880)
			switch via {
			case "button":
				hover(t, tt, s.Title)
				clickBoard(t, tt, "Continue on the board")
			case "menu":
				choose(t, tt, s.Title, "Continue on the board")
			case "detail":
				b.selectedSession = s.key()
				tt.Frame()
				if rectOf(t, tt, "Continue on the board").X < 1440-detailWidth {
					t.Fatal("expected the Continue button in the detail pane")
				}
				clickBoard(t, tt, "Continue on the board")
			}
			if len(b.Tasks) != 1 || b.selected != b.Tasks[0] || b.selected.SessionRef != s.ID || b.selectedSession != "" {
				t.Fatal("Continue did not open the new task")
			}
			tt.Type("One more change")
			if !tt.Focused("Reply") || b.selected.draft != "One more change" {
				t.Fatalf("reply after Continue: %q", b.selected.draft)
			}
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Frame()
			if !tt.Focused("Search") {
				t.Fatal("reply took focus back")
			}
		})
	}
}

func TestOpenCardKeepsNavigation(t *testing.T) {
	for _, via := range []string{"click", "enter"} {
		t.Run(via, func(t *testing.T) {
			b := newBoard("")
			first := &Task{ID: 1, Title: "First", Agent: "claude", Status: Review, SessionRef: "s"}
			b.Tasks = []*Task{first, {ID: 2, Title: "Next", Agent: "claude", Status: Review}}
			tt := ui.NewTester(b.view, 1440, 880)
			if via == "click" {
				clickBoard(t, tt, first.Title)
			} else {
				tt.Key(0, ui.KeyJ)
				tt.Key(0, ui.KeyEnter)
			}
			rectOf(t, tt, "Reply")
			tt.TypeKey(0, ui.KeyJ, "j")
			if b.selected != first || !tt.Focused("Next") || first.draft != "" {
				t.Fatal("opening the card interrupted navigation")
			}
		})
	}
}

func TestCardMergeError(t *testing.T) {
	b := newBoard("")
	queue := make(chan func(), 1)
	b.update = func(f func()) { queue <- f }
	// The checkout is on main, so merging into release will fail.
	task := &Task{Title: "Work", Agent: "claude", Status: Review, Result: "Finished",
		WS: &Workspace{Repo: testRepo(t), Base: "release", Branch: "feature"}, Changes: Changes{Files: 1}}
	b.Tasks = []*Task{task}
	tt := ui.NewTester(b.view, 1440, 880)
	choose(t, tt, task.Title, "Merge into release")
	for task.merging {
		(<-queue)()
	}
	tt.Frame()
	if b.selected != nil || task.Status != Review || task.Err == "" || !tt.HasText(task.Err) {
		t.Fatalf("merge error %q missing from review card: %q", task.Err, tt.Texts())
	}
	task.Question = &Question{Text: "Which branch?"}
	tt.Frame()
	if !tt.HasText(task.Err) || !tt.HasText(task.Question.Text) {
		t.Fatal("the card must show both the question and the error")
	}
	task.Status, task.Question, task.Err = Done, nil, "pull request: push failed"
	tt.Frame()
	if !tt.HasText(task.Err) {
		t.Fatal("missing error on Done card")
	}
}

func TestCardQuestionStillAllowsConfirmInDetail(t *testing.T) {
	b := newBoard("")
	task := &Task{Title: "Work", Agent: "claude", Status: Confirm, Plans: []string{"Plan"}, Question: &Question{Text: "Which branch?"}, SessionRef: "s"}
	b.Tasks = []*Task{task}
	tt := ui.NewTester(b.view, 1440, 880)
	hover(t, tt, task.Title)
	if tt.HasText("Confirm plan") {
		t.Fatal("unexpected Confirm plan on the card")
	}
	clickBoard(t, tt, task.Title)
	if !tt.HasText("Confirm plan") {
		t.Fatal("missing Confirm plan in detail")
	}
}

func TestCardMenu(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Dir: "/x/app", Agent: "claude", Status: Review, WS: &Workspace{Base: "main", Branch: "feature"}, Changes: Changes{Files: 1}}
	b.Tasks = []*Task{task}
	var copied string
	b.copyText = func(s string) { copied = s }
	tt := ui.NewTester(b.view, 1440, 880)
	for _, label := range []string{"Open PR", "Update PR"} {
		tt.Frame()
		if err := tt.RightClick(task.Title); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{label, "Merge into main", "Open in " + editorApp().Name, "Open in " + terminalApp().Name, "Copy"} {
			if !slices.Contains(tt.Menu(), want) {
				t.Errorf("missing %q from %q", want, tt.Menu())
			}
		}
		tt.CloseMenu()
		task.PR = "https://example.org/pull/1"
	}
	for name, want := range map[string]string{"Title": task.Title, "Folder": task.Dir, "Branch": task.WS.Branch, "PR link": task.PR} {
		choose(t, tt, task.Title, "Copy", name)
		if copied != want {
			t.Errorf("%s copied %q", name, copied)
		}
	}
	for _, busy := range []*bool{&task.merging, &task.pushing} {
		*busy = true
		tt.Frame()
		if err := tt.RightClick(task.Title); err != nil {
			t.Fatal(err)
		}
		for _, label := range []string{"Merge into main", "Update PR"} {
			if tt.ChooseMenuItem(label) == nil {
				t.Fatal("busy action enabled")
			}
		}
		tt.CloseMenu()
		*busy = false
	}
	choose(t, tt, task.Title, "Show only this project")
	choose(t, tt, task.Title, "Show only this agent")
	if b.project != task.Dir || b.filter != task.Agent {
		t.Fatal("filters not applied")
	}
	choose(t, tt, task.Title, "Open")
	if b.selected != task {
		t.Fatal("Open missed")
	}
	choose(t, tt, task.Title, "Mark as unread")
	if !task.Unread || b.selected != nil {
		t.Fatal("marked read again")
	}
	choose(t, tt, task.Title, "Mark as read")
	if task.Unread {
		t.Fatal("still unread")
	}
	choose(t, tt, task.Title, "Mark as unread")
	choose(t, tt, task.Title, "Move to", "Done")
	if task.Status != Done || task.Unread {
		t.Fatal("Move to Done left it unread")
	}
}

func TestCardPress(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Work", Agent: "claude", Status: Review, Unread: true, Result: "All good\nMore details"}
	b.Tasks = []*Task{task}
	tt := ui.NewTester(b.view, 1440, 880)
	card, note := rectOf(t, tt, task.Title), rectOf(t, tt, "All good")
	hover(t, tt, task.Title)
	tt.Advance(time.Second)
	if card != rectOf(t, tt, task.Title) || note != rectOf(t, tt, "All good") || tt.HasText("More details") {
		t.Fatal("hover changed geometry or result")
	}
	btn, to := rectOf(t, tt, "Mark done"), rectOf(t, tt, "Done")
	tt.Press(btn.X+5, btn.Y+5)
	tt.Move(to.X, to.Y+150)
	tt.Release(to.X, to.Y+150)
	if task.Status != Review || b.selected != nil || !task.Unread {
		t.Fatal("button drag moved or opened the card")
	}
	hover(t, tt, task.Title)
	clickBoard(t, tt, "Mark done")
	if task.Status != Done || b.selected != nil || task.Unread {
		t.Fatal("button click opened the card or failed to mark it done")
	}
}

func TestCardRunStopCancel(t *testing.T) {
	g := &gated{gates: map[string]chan struct{}{"first": make(chan struct{})}}
	g.install(t)
	b, drain := boardWith(t)
	b.MaxRunning, b.dir = 1, t.TempDir()
	b.quickAdd("first", "claude")
	b.quickAdd("next", "claude")
	tt := ui.NewTester(b.view, 1440, 880)
	for _, name := range []string{"first", "next"} {
		hover(t, tt, name)
		clickBoard(t, tt, "Run")
	}
	if b.Tasks[0].Status != Running || b.Tasks[1].Status != Queued || b.selected != nil {
		t.Fatal("run opened a detail or did not start")
	}
	hover(t, tt, "next")
	clickBoard(t, tt, "Cancel")
	hover(t, tt, "first")
	clickBoard(t, tt, "Stop")
	drain(b.Tasks[0])
	if b.Tasks[0].Status != Todo || b.Tasks[1].Status != Todo || b.selected != nil {
		t.Fatal("stop or cancel failed")
	}
}

func TestComposerEscape(t *testing.T) {
	for _, focus := range []string{"Prompt", "Search"} {
		t.Run(focus, func(t *testing.T) {
			b := newBoard("")
			task := &Task{Title: "Work", Agent: "claude", Status: Todo}
			b.Tasks, b.selected, b.search = []*Task{task}, task, task.Title
			tt := ui.NewTester(b.view, 1440, 880)
			tt.Key(ui.Cmd, ui.KeyN)
			clickBoard(t, tt, "Prompt")
			tt.Type("Keep this")
			if focus == "Search" {
				tt.Key(ui.Cmd, ui.KeyF)
			}
			tt.Key(0, ui.KeyEscape)
			if b.composing || b.prompt != "Keep this" || b.selected != task || b.search != task.Title {
				t.Fatal("Escape should close only the composer and keep its draft")
			}
			tt.Key(0, ui.KeyEscape)
			if b.selected != nil || !b.filtered() {
				t.Fatal("second Escape should close only the detail")
			}
			tt.Key(0, ui.KeyEscape)
			if b.filtered() {
				t.Fatal("third Escape should clear filters")
			}
		})
	}
}

func TestQuickAddEscape(t *testing.T) {
	for _, focus := range []string{"text", "agent"} {
		t.Run(focus, func(t *testing.T) {
			b := newBoard("")
			b.quickAdding, b.filter = true, "claude"
			tt := ui.NewTester(b.view, 1440, 880)
			tt.Type("Keep this")
			if focus == "agent" {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Agent") {
					t.Fatal("Tab missed the agent select")
				}
			}
			tt.Key(0, ui.KeyEscape)
			if b.quickAdding || b.quick != "Keep this" || !b.filtered() {
				t.Fatalf("open %v, draft %q, filter %q", b.quickAdding, b.quick, b.filter)
			}
		})
	}
}

func TestCardActionTab(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "First", Status: Review}
	b.Tasks = []*Task{task, {ID: 2, Title: "Next", Status: Review}}
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Key(0, ui.KeyJ)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Mark done") {
		t.Fatal("Tab lost the card action")
	}
	tt.Key(0, ui.KeyEnter)
	if task.Status != Done || b.selected != nil {
		t.Fatal("Enter did not mark just the first card done")
	}
	tt.Key(0, ui.KeyJ)
	if !tt.Focused("Next") {
		t.Fatal("J did not return to card navigation")
	}
}

func TestNavigation(t *testing.T) {
	b := newBoard("")
	b.Tasks = []*Task{
		{ID: 1, Title: "First", Agent: "claude", Status: Todo, Unread: true},
		{ID: 2, Title: "Next", Agent: "claude", Status: Todo},
		{ID: 3, Title: "Hidden", Agent: "claude", Status: Review},
		{ID: 4, Title: "Last", Agent: "claude", Status: Done},
	}
	b.setCollapsed(Review, true)
	tt := ui.NewTester(b.view, 1000, 560)
	for _, key := range []ui.Key{ui.KeyJ, ui.KeyDown} {
		tt.Key(ui.Cmd, ui.KeyF)
		tt.Type("missing")
		tt.Key(0, ui.KeyEscape)
		if tt.Focused("Board title") || tt.Focused("Search") {
			t.Fatal("focus stuck on header")
		}
		tt.Key(0, key)
		if !tt.Focused("First") || !tt.HasText("Run") {
			t.Fatal("no first focus after Escape")
		}
	}
	for _, step := range []struct {
		k     ui.Key
		label string
	}{
		{ui.KeyJ, "Next"}, {ui.KeyK, "First"}, {ui.KeyDown, "Next"}, {ui.KeyUp, "First"},
		{ui.KeyL, "Last"}, {ui.KeyH, "First"}, {ui.KeyRight, "Last"}, {ui.KeyLeft, "First"},
	} {
		tt.Key(0, step.k)
		if !tt.Focused(step.label) {
			t.Fatalf("%v: not on %s", step.k, step.label)
		}
		r := rectOf(t, tt, step.label)
		if r.X < sidebarWidth || r.X+r.W > 1000 {
			t.Fatalf("not scrolled into view: %+v", r)
		}
	}
	if !b.Tasks[0].Unread || b.selected != nil {
		t.Fatal("navigation read the task")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !slices.Contains(tt.Menu(), "Open") {
		t.Fatal("no keyboard menu")
	}
	tt.CloseMenu()
	b.filter = "claude"
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		if b.selected != b.Tasks[0] || b.Tasks[0].Unread {
			t.Fatal("did not open and read")
		}
		tt.Key(0, ui.KeyEscape)
		if b.selected != nil || !b.filtered() {
			t.Fatal("Escape should only close detail")
		}
	}
	tt.Key(0, ui.KeyEscape)
	if b.filtered() {
		t.Fatal("Escape did not clear filters")
	}
}

func TestCollapse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	b := newBoard(path)
	onlyInstalled(t)
	b.quickAdd("First", "claude")
	b.Tasks[0].Unread = true
	tt := ui.NewTester(b.view, 1440, 880)
	before := rectOf(t, tt, "Running").X
	hover(t, tt, "To Do")
	clickBoard(t, tt, "Collapse To Do")
	if !newBoard(path).Collapsed[Todo] || rectOf(t, tt, "Expand To Do").W != 40 || rectOf(t, tt, "Running").X >= before || tt.HasText("First") || tt.HasText("Failed") {
		t.Fatal("collapse failed")
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	if b.selected != b.Tasks[0] {
		t.Fatal("Cmd+J missed a collapsed card")
	}
	tt.Key(0, ui.KeyEscape)
	b.openNotice(noticeID(1))
	if b.selected != b.Tasks[0] {
		t.Fatal("notice missed a collapsed card")
	}
	tt.Key(0, ui.KeyEscape)
	clickBoard(t, tt, "Auto pickup")
	if !b.AutoPickup || !b.Collapsed[Todo] {
		t.Fatal("Auto expanded the column")
	}
	tt.Key(ui.Cmd, ui.KeyN)
	if !b.composing {
		t.Fatal("no composer")
	}
	clickBoard(t, tt, "Cancel")
	clickBoard(t, tt, "Add a task")
	if !b.quickAdding || b.Collapsed[Todo] || newBoard(path).Collapsed[Todo] {
		t.Fatal("quick add did not expand")
	}
	tt.Key(0, ui.KeyEscape)
	if b.quickAdding {
		t.Fatal("Escape left quick add open")
	}
	hover(t, tt, "Done")
	clickBoard(t, tt, "Collapse Done")
	from, to := rectOf(t, tt, "First"), rectOf(t, tt, "Expand Done")
	b.Tasks[0].Unread = true
	tt.Press(from.X+10, from.Y+10)
	tt.Move(to.X+10, to.Y+100)
	tt.Release(to.X+10, to.Y+100)
	if b.Tasks[0].Status != Done || b.Tasks[0].Unread || !b.Collapsed[Done] {
		t.Fatal("drop on collapsed Done")
	}
	clickBoard(t, tt, "Expand Done")
	if !tt.HasText("First") || newBoard(path).Collapsed[Done] {
		t.Fatal("did not expand")
	}
}

func TestCardTime(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for _, tc := range []struct {
		s    Status
		d    time.Duration
		want string
	}{
		{Running, 252 * time.Second, "4m 12s"}, {Running, 64 * time.Minute, "1h 04m"}, {Confirm, 12 * time.Minute, "waiting 12m"}, {Done, time.Hour, "1h"},
	} {
		i := boardItem{task: &Task{Status: tc.s}, at: now.Add(-tc.d)}
		if got := cardTime(now, i); got != tc.want {
			t.Errorf("%s: %q", tc.s, got)
		}
	}
	b := newBoard("")
	b.Tasks = []*Task{{Title: "Work", Status: Todo}}
	var frames int
	tt := ui.NewTester(func(c *ui.Context) { frames++; b.view(c) }, 1440, 880)
	tt.Advance(time.Second)
	n := frames
	tt.Advance(4 * time.Second)
	if frames != n || tt.FramePending() {
		t.Fatalf("idle board drew %d more frames, pending: %v", frames-n, tt.FramePending())
	}
	b.now = tt.Now
	b.Tasks[0].Status = Running
	b.setCollapsed(Running, true) // no card pulse to wake it
	tt.Frame()
	n = frames
	tt.Advance(time.Second)
	if frames == n {
		t.Fatal("no timer while running")
	}
	b.setCollapsed(Running, false)
	tt.Frame()
	if !tt.HasText("0m 01s") {
		t.Fatalf("timer did not advance: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("0m 02s") && !tt.HasText("0m 03s") {
		t.Fatalf("visible timer did not advance: %q", tt.Texts())
	}
}

func TestCardHeaderAlignment(t *testing.T) {
	b := newBoard("")
	for id, s := range columns {
		b.Tasks = append(b.Tasks, &Task{ID: id + 1, Status: s, Title: fmt.Sprint("task-", id)})
	}
	tt := ui.NewTester(b.view, 1440, 880)
	y := rectOf(t, tt, "task-0").Y
	for _, task := range b.Tasks {
		if r := rectOf(t, tt, task.Title); r.Y != y {
			t.Errorf("%s: y %v, want %v", task.Status, r.Y, y)
		}
	}
}

func TestNavigationLeavesControlsAlone(t *testing.T) {
	b := newBoard("")
	task := &Task{ID: 1, Title: "Target", Dir: "/work/one", Agent: "claude", Status: Review, Plans: []string{"Plan"}}
	b.Tasks = []*Task{task}
	b.selected = task
	tt := ui.NewTester(b.view, 1440, 880)
	clickBoard(t, tt, "Activity")
	tt.Key(0, ui.KeyDown)
	if b.tab != "Plan" || tt.Focused("Target") {
		t.Fatal("Down missed the detail tabs")
	}
	rounds := b.rounds
	clickBoard(t, tt, "Rounds")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if rounds == b.rounds || tt.Focused("Target") {
		t.Fatal("Down missed the select")
	}
	clickBoard(t, tt, "Project")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if b.selected != task || tt.Focused("Target") || tt.HasText("one (1)") {
		t.Fatal("Escape left the menu and closed detail")
	}
	for range 40 {
		if tt.Focused("Agents at once") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	old := b.maxRunning()
	tt.Key(0, ui.KeyDown)
	if b.maxRunning() != old-1 || tt.Focused("Target") {
		t.Fatal("Down missed the stepper")
	}
}

func TestCardNarrow(t *testing.T) {
	b := newBoard("")
	s := &Session{ID: "outside", Title: "Session", Agent: "claude"}
	task := &Task{ID: 123, Title: "Task", Agent: "antigravity", Dir: "/project", Status: Confirm, Plans: []string{"test"}, Unread: true}
	b.Tasks = []*Task{task, {ID: 2, Title: "Error", Status: Failed}}
	b.sessions = []*Session{s}
	b.moveSession(s, Review)
	tt := ui.NewTester(b.view, 1000, 560)
	for _, c := range []struct {
		title   string
		buttons []string
	}{
		{"Task", []string{"Confirm plan"}}, {"Session", []string{"Continue on the board", "Dismiss"}},
	} {
		before := rectOf(t, tt, c.title)
		if before.W != 130 {
			t.Fatalf("expected a 150-point column, got a %v-point card", before.W)
		}
		tt.Key(0, ui.KeyDown)
		if !tt.Focused(c.title) || before != rectOf(t, tt, c.title) {
			t.Errorf("focus moved %s", c.title)
		}
		if c.title == "Task" {
			id := rectOf(t, tt, "#123")
			if id.X+id.W > before.X+before.W {
				t.Errorf("ID at %+v outside %+v", id, before)
			}
		}
		for _, label := range c.buttons {
			r := rectOf(t, tt, label)
			if r.X < before.X || r.X+r.W > before.X+before.W || r.Y < before.Y || r.Y+r.H > before.Y+before.H {
				t.Errorf("%s at %+v outside %+v", label, r, before)
			}
		}
	}
}

func TestCardConfirm(t *testing.T) {
	(&gated{}).install(t)
	b, drain := boardWith(t)
	task := &Task{ID: 1, Title: "Work", Prompt: "Plan", Dir: t.TempDir(), Agent: "claude", Status: Confirm, Plans: []string{"start"}}
	b.Tasks = []*Task{task}
	tt := ui.NewTester(b.view, 1440, 880)
	hover(t, tt, task.Title)
	clickBoard(t, tt, "Confirm plan")
	drain(task)
	if b.selected != nil || task.Status != Review {
		t.Fatal("confirmation opened detail or failed")
	}
}

func TestCardWorkspaceActions(t *testing.T) {
	for _, tc := range []struct {
		status                 Status
		base                   string
		files                  int
		merged, merge, publish bool
	}{
		{Review, "main", 1, false, true, true},
		{Done, "main", 1, false, true, true},
		{Failed, "main", 1, false, false, true},
		{Confirm, "main", 1, false, false, true},
		{Running, "main", 1, false, false, false},
		{Queued, "main", 1, false, false, false},
		{Review, "", 1, false, false, false},
		{Review, "main", 0, false, false, false},
		{Done, "main", 1, true, false, false},
	} {
		b := newBoard("")
		task := &Task{Title: "Work", Agent: "claude", Status: tc.status, WS: &Workspace{Base: tc.base}, Changes: Changes{Files: tc.files}, Merged: tc.merged}
		b.Tasks, b.selected = []*Task{task}, task
		if tc.status == Queued {
			b.queue = b.Tasks
		}
		tt := ui.NewTester(b.view, 1440, 880)
		if err := tt.RightClick(task.Title); err != nil {
			t.Fatal(err)
		}
		for label, want := range map[string]bool{"Merge into " + tc.base: tc.merge, "Open PR": tc.publish} {
			if tt.HasText(label) != want || slices.Contains(tt.Menu(), label) != want {
				t.Errorf("%+v: %q in detail %v, menu %q", tc, label, tt.HasText(label), tt.Menu())
			}
		}
	}
}

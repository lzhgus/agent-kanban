package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestColumnOrder(t *testing.T) {
	now := time.Unix(1700000000, 0)
	old, recent := now.Add(-time.Hour), now.Add(-time.Minute)
	b := newBoard("")
	b.Tasks = []*Task{
		{Title: "second", Status: Queued}, {Title: "first", Status: Queued},
		{Title: "a", Status: Todo, Since: recent}, {Title: "b", Status: Todo, Since: old},
		{Title: "short", Status: Running, Since: recent}, {Title: "long", Status: Running, Since: old},
		{Title: "plan", Status: Confirm, Since: recent}, {Title: "question", Status: Review, Question: &Question{}, Since: old},
		{Title: "ready", Status: Review, Since: old}, {Title: "new", Status: Review, Since: now},
		{Title: "undated", Status: Review}, {Title: "undated-plan", Status: Confirm},
		{Title: "legacy", Status: Done}, {Title: "x", Status: Done, Since: old}, {Title: "y", Status: Done, Since: old},
		{Title: "z", Status: Done, Since: now}, {Title: "unknown", Status: Failed}, {Title: "error", Status: Failed, Since: old},
	}
	b.queue = []*Task{b.Tasks[1], b.Tasks[0]}
	b.sessions = []*Session{
		{ID: "1", Title: "working", Working: true, Updated: now},
		{ID: "2", Title: "idle", Updated: recent},
		{ID: "3", Title: "dismissed", Updated: recent},
		{ID: "4", Title: "failed", Failed: "oops", Updated: recent},
	}
	b.Placed[b.sessions[2].key()] = placement{Status: Done, At: recent.UnixMilli()}
	for s, want := range map[Status]string{
		Todo: "a b", Running: "long short working first second",
		Review: "question plan undated-plan undated new idle ready", Done: "z dismissed x y legacy", Failed: "failed error unknown",
	} {
		var titles []string
		for _, i := range b.items(s, now).items {
			if i.task != nil {
				titles = append(titles, i.task.Title)
			} else {
				titles = append(titles, i.session.Title)
			}
		}
		if got := strings.Join(titles, " "); got != want {
			t.Errorf("%s: %q, want %q", s, got, want)
		}
	}
}

func TestFind(t *testing.T) {
	b := newBoard("")
	now := time.Unix(1700000000, 0)
	b.Tasks = []*Task{
		{ID: 9, Status: Review, Title: "Login", Prompt: "fix cookie", Agent: "claude", Model: "small", Dir: "/x/app",
			WS: &Workspace{Branch: "feature/auth"}, PR: "https://example.org/pull/61"},
		{Status: Review, Title: "Login", Agent: "claude", Dir: "/y/app"},
		{Status: Review, Title: "Other", Agent: "claude", Dir: "/x/app"},
	}
	b.sessions = []*Session{{Title: "Login bug", Updated: now, Agent: "codex", Model: "large", Dir: "/x/app"}}
	for _, c := range []struct {
		query, dir, agent string
		want              int
	}{
		{" LOGIN   cookie CLAUDE small /x/ AUTH pull/61 #9", "", "", 1},
		{"login cookie #8", "", "", 0},
		{"bug CoDeX LARGE /APP", "", "", 1},
		{"login", "/x/app", "", 2},
		{"login", "/x/app", "claude", 1},
	} {
		b.search, b.project, b.filter = c.query, c.dir, c.agent
		col := b.items(Review, now)
		if len(col.items) != c.want || col.hidden != 4-c.want {
			t.Errorf("%+v: got %d, hidden %d", c, len(col.items), col.hidden)
		}
	}
}

func TestDoneWindow(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for window, age := range map[string]time.Duration{"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour} {
		b := newBoard("")
		b.DoneWindow = window
		edge := now.Add(-age)
		b.Tasks = []*Task{{Status: Done}, {Status: Done, Since: edge}, {Status: Done, Since: edge.Add(-1)}}
		b.sessions = []*Session{{Updated: edge.Add(-1)}}
		col := b.items(Done, now)
		if len(col.items) != 2 || col.items[0].task != b.Tasks[1] || col.items[1].task != b.Tasks[0] || col.older != 2 {
			t.Errorf("%s: %+v", window, col)
		}
		b.DoneWindow = "All"
		if col := b.items(Done, now); len(col.items) != 4 || col.older != 0 {
			t.Errorf("All: %+v", col)
		}
	}
}

func TestSince(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	if err := os.WriteFile(path, []byte(`{"Tasks":[{"ID":1,"Status":"Done","Title":"legacy","Prompt":"keep"}],"NextID":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	b := newBoard(path)
	now := time.Unix(1700000000, 0)
	b.now = func() time.Time { return now }
	b.save()
	if data, err := os.ReadFile(path); err != nil || strings.Contains(string(data), "Since") || !b.Tasks[0].Since.IsZero() {
		t.Fatalf("old board: %s, %v", data, err)
	}
	b.filter, b.project, b.search = "claude", "/x/app", "legacy"
	b.quickAdd("new", "claude")
	if !b.Tasks[1].Since.Equal(now) {
		t.Error("new task has no creation time")
	}
	now = now.Add(time.Hour)
	b.move(b.Tasks[0], Review)
	b = newBoard(path)
	if b.filtered() {
		t.Fatal("filters survived restart")
	}
	b.save()
	if task := b.Tasks[0]; !task.Since.Equal(now) || task.Prompt != "keep" || task.Status != Review {
		t.Errorf("after restart: %+v", task)
	}
}

func TestSinceConsecutiveTurns(t *testing.T) {
	(&gated{}).install(t)
	b, drain := boardWith(t)
	now := time.Unix(1700000000, 0)
	b.now = func() time.Time { return now }
	task := addTask(b, t.TempDir(), "first")
	if !task.Since.Equal(now) {
		t.Fatal("first turn not stamped")
	}
	task.Asides = []string{"another"}
	now = now.Add(time.Minute)
	for task.Runs == 1 && task.Status == Running {
		(<-queue)()
	}
	if task.Runs != 2 || task.Status != Running || !task.Since.Equal(now) {
		t.Errorf("second turn: %+v", task)
	}
	drain(task)
}

func clickBoard(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func typeBoardKeys(tt *ui.Tester) {
	for i, key := range []ui.Key{ui.KeyJ, ui.KeyK, ui.KeyH, ui.KeyL, ui.KeySlash} {
		tt.TypeKey(0, key, string("jkhl/"[i]))
	}
}

func TestSearchView(t *testing.T) {
	b := newBoard("")
	b.Tasks = []*Task{
		{ID: 1, Title: "Fix login", Agent: "claude", Dir: "/x/app", Status: Todo},
		{ID: 2, Title: "Other", Agent: "claude", Dir: "/y/app", Status: Todo, Unread: true},
	}
	b.sessions = []*Session{{ID: "s", Title: "Login page", Agent: "codex", Dir: "/x/app", Working: true}}
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Key(0, ui.KeySlash)
	tt.Type("LOGIN")
	if !tt.Focused("Search") || !tt.HasText("Fix login") || tt.HasText("Other") || !tt.HasText("1 hidden by filters") {
		t.Fatalf("search: %q", tt.Texts())
	}
	typeBoardKeys(tt)
	if b.search != "LOGINjkhl/" {
		t.Errorf("slash in search: %q", b.search)
	}
	tt.Key(0, ui.KeyEscape)
	if active, _ := tt.TextInputActive(); active {
		t.Error("Escape left a text input active")
	}
	if tt.Focused("Search") || b.search != "" || !tt.HasText("Other") {
		t.Fatalf("Escape: focused %v, query %q, texts %q", tt.Focused("Search"), b.search, tt.Texts())
	}
	clickBoard(t, tt, "Project")
	clickBoard(t, tt, "x/app (2)")
	clickBoard(t, tt, "claude")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("fix")
	if !tt.HasText("x/app") || b.project != "/x/app" || b.filter != "claude" || b.search != "fix" || tt.HasText("Login page") || tt.HasText("Other") {
		t.Fatalf("filters: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	if b.selected != b.Tasks[1] {
		t.Fatal("Cmd+J missed a hidden task")
	}
	b.selected = nil
	b.openNotice(noticeID(2))
	if b.selected != b.Tasks[1] {
		t.Fatal("notification missed a hidden task")
	}
	clickBoard(t, tt, "Clear")
	if b.filtered() || !tt.HasText("Login page") || tt.HasText("hidden by filters") {
		t.Fatalf("Clear: %q", tt.Texts())
	}
}

func TestSlashWhileTyping(t *testing.T) {
	b := newBoard("")
	b.composing = true
	b.Tasks = []*Task{{ID: 1, Title: "Target", Status: Todo}}
	tt := ui.NewTester(b.view, 1440, 880)
	clickBoard(t, tt, "Prompt")
	typeBoardKeys(tt)
	if b.prompt != "jkhl/" || tt.Focused("Search") {
		t.Errorf("prompt: %q", b.prompt)
	}
	b.composing, b.quickAdding = false, true
	tt.Frame()
	typeBoardKeys(tt)
	if b.quick != "jkhl/" || tt.Focused("Search") {
		t.Errorf("quick add: %q", b.quick)
	}
	b.quickAdding = false
	b.selected = &Task{Status: Review, SessionRef: "s", Agent: "claude"}
	tt.Frame()
	clickBoard(t, tt, "Reply")
	typeBoardKeys(tt)
	if b.selected.draft != "jkhl/" || tt.Focused("Search") {
		t.Errorf("reply: %q", b.selected.draft)
	}
}

func TestSlashInDiff(t *testing.T) {
	b, _ := boardWith(t)
	repo := testRepo(t)
	b.selected = &Task{ID: 1, Status: Review, WS: &Workspace{Worktree: repo, BaseSHA: gitT(t, repo, "rev-parse", "HEAD")}}
	b.Tasks = []*Task{b.selected}
	b.tab = "Changes"
	state := &editor.DiffState{Old: editor.NewBuffer("a"), New: editor.NewBuffer("b"), Layout: editor.DiffUnified, Editable: true}
	b.diff = &diffPane{task: b.selected, path: "app/main.go", files: []fileChange{{Path: "app/main.go"}}, state: state, saved: state.New.Version()}
	tt := ui.NewTester(func(c *ui.Context) {
		b.view(c)
		c.Resolve(b.diffFocus).Label("Diff editor")
	}, 1440, 880)
	clickBoard(t, tt, "Diff editor")
	for _, key := range []ui.Key{ui.KeyJ, ui.KeyK, ui.KeyH, ui.KeyL, ui.KeySlash} {
		tt.Key(0, key)
		if tt.Focused("Search") {
			t.Fatal("search stole focus from diff")
		}
	}
	tt.Type("jkhl/")
	if !strings.Contains(state.New.String(), "jkhl/") || tt.Focused("Search") {
		t.Fatalf("slash in diff: %q, search focused: %v", state.New.String(), tt.Focused("Search"))
	}
	(<-queue)() // the edit was saved in the scratch repository
}

func TestDoneView(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	b := newBoard(path)
	tt := ui.NewTester(b.view, 1440, 880)
	b.Tasks = []*Task{{Title: "Earlier", Status: Done, Since: tt.Now().Add(-48 * time.Hour), stamped: Done}}
	tt.Frame()
	if b.DoneWindow != "7d" || !tt.HasText("Earlier") {
		t.Fatal("expected the last week")
	}
	clickBoard(t, tt, "Done window")
	clickBoard(t, tt, "24h")
	if tt.HasText("Earlier") || !tt.HasText("Show 1 older") || newBoard(path).DoneWindow != "24h" {
		t.Fatalf("24h: %q", tt.Texts())
	}
	clickBoard(t, tt, "Show 1 older")
	if !tt.HasText("Earlier") || newBoard(path).DoneWindow != "All" {
		t.Fatal("older did not switch to All")
	}
}

func TestShowMore(t *testing.T) {
	b := newBoard("")
	for id := 1; id <= 101; id++ {
		b.Tasks = append(b.Tasks, &Task{ID: id, Title: fmt.Sprintf("Task %03d", id), Status: Todo})
	}
	tt := ui.NewTester(b.view, 1440, 880)
	for _, limit := range []int{50, 100} {
		if !tt.HasText(fmt.Sprintf("Task %03d", limit)) || tt.HasText(fmt.Sprintf("Task %03d", limit+1)) {
			t.Fatalf("expected %d cards", limit)
		}
		tt.Scroll(320, 300, 0, 20000)
		clickBoard(t, tt, "Show more")
	}
	if !tt.HasText("Task 101") || tt.HasText("Show more") {
		t.Fatal("missing last card")
	}
}

func TestNarrowHeader(t *testing.T) {
	b := newBoard("")
	b.selected = &Task{ID: 1, Title: "Fix login", Agent: "antigravity", Status: Todo}
	b.filter, b.project = "antigravity", "/x/a-very-long-project-name"
	tt := ui.NewTester(b.view, 1000, 560)
	x := float32(sidebarWidth)
	for _, label := range []string{"Board title", "Search", "Project", "Clear"} {
		r, ok := tt.Find(label)
		if !ok || r.W < 30 || r.X < x || r.X+r.W > 1000-detailWidth-16 {
			t.Errorf("%s at %+v, after %v", label, r, x)
		}
		x = r.X + r.W
	}
}

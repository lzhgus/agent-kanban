package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// snap writes the tester's frame to $SNAP_DIR/name.png, to look at.
func snap(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("SNAP_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

// projectBoard is a board with a project linked to the OpenBot fixture's
// channel, and cards with Trello's parts.
func projectBoard(t *testing.T) (*board, *Project) {
	path := openBotFixture(t)
	b, _ := boardWith(t)
	w := newWatcher()
	b.openbot, b.obWatcher = readOpenBot(w, path), w
	t.Setenv("AGENT_KANBAN_OPENBOT_DB", path)
	pr := b.newProject("Website", "sky", t.TempDir(), []string{"a1", "a2"}, "c1")
	b.Current = pr.ID
	pr.Labels[0].Name = "Frontend"
	pr.Labels[3].Name = "Bug"
	x := b.addCard(pr, pr.Lists[0], "Fix the login form", "claude")
	x.Labels, x.Members, x.Cover = []int{pr.Labels[0].ID, pr.Labels[3].ID}, []string{"a1"}, "purple"
	x.Due = time.Now().Add(-time.Hour)
	x.Prompt = "Fix the login form\n\nIt rejects valid emails."
	x.Checklists = []*Checklist{{ID: pr.next(), Title: "Steps", Items: []*CheckItem{{ID: pr.next(), Text: "Reproduce", Done: true}, {ID: pr.next(), Text: "Fix"}}}}
	x.Comments = []Comment{{At: time.Now(), Text: "Seen on Safari too."}}
	y := b.addCard(pr, pr.Lists[0], "Write the release notes", "codex")
	y.Members, y.Due = []string{"a1", "a2"}, time.Now().Add(72*time.Hour)
	b.addCard(pr, pr.Lists[3], "Set up CI", "claude")
	return b, pr
}

func TestProjectBoardView(t *testing.T) {
	b, pr := projectBoard(t)
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Frame()
	for _, s := range []string{"Website", "To Do", "Doing", "Review", "Done", "Fix the login form", "Frontend", "1/2",
		"@Alan Turing check the last MR", "deploy", "Add another list", "WEB"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
	snap(t, tt, "board")
	tt.SetDark(true)
	tt.Frame()
	snap(t, tt, "board-dark")
	tt.SetDark(false)

	// Trello's composer: Enter adds a card and stays open for the next.
	if err := tt.Click("Add a card"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ship the pricing page")
	tt.TypeKey(0, ui.KeyEnter, "\n")
	if cards := b.cards(pr, pr.Lists[0]); len(cards) != 3 || cards[2].Title != "Ship the pricing page" {
		t.Fatalf("after adding: %d cards", len(cards))
	}
	tt.Key(0, ui.KeyEscape)

	// A new list.
	if err := tt.Click("Add another list"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Backlog")
	tt.TypeKey(0, ui.KeyEnter, "\n")
	if len(pr.Lists) != 5 || pr.Lists[4].Name != "Backlog" || pr.Lists[4].Status != "" {
		t.Fatalf("lists %d", len(pr.Lists))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Search filters the cards.
	f := b.filterOf(pr)
	f.Query = "release"
	tt.Frame()
	if tt.HasText("Fix the login form") || !tt.HasText("Write the release notes") {
		t.Errorf("search: %q", tt.Texts())
	}
	f.clear()
	tt.Frame()

	// The filter panel.
	if err := tt.Click("Filter cards"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("No members") || !tt.HasText("Ada Lovelace") || !tt.HasText("Overdue") {
		t.Errorf("filter panel: %q", tt.Texts())
	}
	snap(t, tt, "filter")
	tt.Key(0, ui.KeyEscape)
}

func TestCardBack(t *testing.T) {
	b, pr := projectBoard(t)
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Frame()
	if err := tt.Click("Fix the login form"); err != nil {
		t.Fatal(err)
	}
	x := b.cardOpen
	if x == nil || !b.cardShown {
		t.Fatal("the back did not open")
	}
	for _, s := range []string{"in list", "Description", "It rejects valid emails.", "Steps", "Reproduce", "50%", "Activity", "Seen on Safari too.",
		"Add to card", "Members", "Labels", "Checklist", "Dates", "Cover", "Overdue"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in the back: %q", s, tt.Texts())
		}
	}
	snap(t, tt, "cardback")

	// Check an item; add one.
	before := x.Checklists[0].Items[1].Done
	if err := tt.Click("Fix"); err != nil { // the item's checkbox is labeled by its text
		t.Fatal(err)
	}
	if x.Checklists[0].Items[1].Done == before {
		t.Error("the item did not toggle")
	}
	if err := tt.Click("Add an item"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Test on Safari")
	tt.TypeKey(0, ui.KeyEnter, "\n")
	if n := len(x.Checklists[0].Items); n != 3 {
		t.Fatalf("items %d", n)
	}

	// A comment, in a taller window: the back scrolls.
	tt.SetSize(1440, 1600)
	if err := tt.Click("Comment"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Looks good")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if n := len(x.Comments); n != 2 {
		t.Fatalf("comments %d", n)
	}

	// Members: toggle the second agent on ("Members" also heads the chips).
	if err := tt.Click("Add member"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Alan Turing"); err != nil {
		t.Fatal(err)
	}
	if !x.hasMember("a2") {
		t.Error("member not added")
	}
	tt.Key(0, ui.KeyEscape)

	// Cover.
	if err := tt.Click("Cover"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("green cover"); err != nil {
		t.Fatal(err)
	}
	if x.Cover != "green" {
		t.Errorf("cover %q", x.Cover)
	}
	tt.Key(0, ui.KeyEscape)

	// Archive closes the back and hides the card.
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !x.Archived || b.cardShown || tt.HasText("Fix the login form") {
		t.Error("archive")
	}
	_ = pr
}

func TestObBackAndBoardDialog(t *testing.T) {
	b, _ := projectBoard(t)
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Frame()
	b.openObTask("t1")
	for i := 0; i < 100 && b.obMsgs["t1"] == nil; i++ { // the thread is read off the main thread
		select {
		case f := <-queue:
			f()
		case <-time.After(50 * time.Millisecond):
		}
	}
	tt.Frame()
	for _, s := range []string{"From OpenBot", "Owner", "Alan Turing", "Instruction", "MR !12 is open", "Spent"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in the OpenBot back: %q", s, tt.Texts())
		}
	}
	snap(t, tt, "obback")
	b.cardShown = false
	tt.Frame()

	// A new board, linked to the channel: its members come with it.
	b.openBoardDialog(nil)
	tt.Frame()
	if !tt.HasText("Create board") || !tt.HasText("OpenBot channel") {
		t.Fatalf("dialog: %q", tt.Texts())
	}
	b.bdName, b.bdChannel = "Mobile", "c1"
	b.bdAgents["a2"] = true
	tt.Frame()
	snap(t, tt, "dialog")
	if err := tt.Click("Create"); err != nil {
		t.Fatal(err)
	}
	pr := b.project(b.Current)
	if pr == nil || pr.Name != "Mobile" || pr.Channel != "c1" || len(pr.Agents) != 1 || pr.Agents[0] != "a2" {
		t.Fatalf("new board %+v", pr)
	}
	tt.Frame()
	if !tt.HasText("Home") || !tt.HasText("Mobile") {
		t.Errorf("sidebar: %q", tt.Texts())
	}
}

// TestDragCard drags a card from To Do onto Done.
func TestDragCard(t *testing.T) {
	b, pr := projectBoard(t)
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Frame()
	from, ok := tt.Find("Write the release notes")
	if !ok {
		t.Fatal("no card")
	}
	to, ok := tt.Find("Set up CI")
	if !ok {
		t.Fatal("no target")
	}
	y := b.cards(pr, pr.Lists[0])[1]
	tt.Press(from.X+from.W/2, from.Y+from.H/2)
	for i := 1; i <= 10; i++ {
		tt.Move(from.X+from.W/2+(to.X-from.X)*float32(i)/10, from.Y+from.H/2+(to.Y+to.H+30-from.Y-from.H/2)*float32(i)/10)
	}
	tt.Release(to.X+to.W/2, to.Y+to.H+30)
	tt.Frame()
	if pr.listOf(y) != pr.Lists[3] || y.Status != Done {
		t.Fatalf("after the drag: %s in %s", y.Status, pr.listOf(y).Name)
	}
}

// TestLiveBoardSnapshot draws a board linked to a channel of a real OpenBot
// database, OPENBOT_LIVE_DB, named by OPENBOT_LIVE_CHANNEL, into SNAP_DIR.
func TestLiveBoardSnapshot(t *testing.T) {
	path, name := os.Getenv("OPENBOT_LIVE_DB"), os.Getenv("OPENBOT_LIVE_CHANNEL")
	if path == "" || name == "" {
		t.Skip("OPENBOT_LIVE_DB and OPENBOT_LIVE_CHANNEL not set")
	}
	b, _ := boardWith(t)
	w := newWatcher()
	b.openbot, b.obWatcher = readOpenBot(w, path), w
	var ch *obChannel
	for _, c := range b.openbot.Channels {
		if c.Name == name {
			ch = c
		}
	}
	if ch == nil {
		t.Fatalf("no channel %q", name)
	}
	pr := b.newProject(ch.Name, "green", t.TempDir(), ch.Members, ch.ID)
	b.Current = pr.ID
	tt := ui.NewTester(b.view, 1440, 880)
	tt.Frame()
	snap(t, tt, "live")
}

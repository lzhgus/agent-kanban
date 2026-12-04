package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestProjectLists(t *testing.T) {
	g := &gated{gates: map[string]chan struct{}{"build it": make(chan struct{})}}
	g.install(t)
	b, drain := boardWith(t)
	dir := t.TempDir()
	pr := b.newProject("Site", "sky", dir, []string{"agent-a"}, "")
	if len(pr.Lists) != 4 || len(pr.Labels) != 6 || pr.statusList(Todo) != pr.Lists[0] {
		t.Fatalf("lists %d, labels %d", len(pr.Lists), len(pr.Labels))
	}
	todo, doing, done := pr.Lists[0], pr.Lists[1], pr.Lists[3]
	backlog := pr.addList("Backlog", "")

	a := b.addCard(pr, todo, "build it", "claude")
	c := b.addCard(pr, todo, "second", "claude")
	if a.Dir != dir || a.Project != pr.ID || !slices.Equal(b.cards(pr, todo), []*Task{a, c}) {
		t.Fatalf("cards %v, dir %q", b.cards(pr, todo), a.Dir)
	}
	// Reorder: c before a.
	b.placeCard(pr, c, todo, a)
	if got := b.cards(pr, todo); !slices.Equal(got, []*Task{c, a}) {
		t.Fatalf("after reorder %v", got)
	}
	// A list of your own keeps the card until its status changes.
	if !b.placeCard(pr, c, backlog, nil) || pr.listOf(c) != backlog {
		t.Fatal("not in the backlog")
	}
	// Doing starts the card; it follows its status to Review when it ends.
	if !b.placeCard(pr, a, doing, nil) || a.Status != Running || pr.listOf(a) != doing {
		t.Fatalf("drop on Doing: %s in %v", a.Status, pr.listOf(a).Name)
	}
	close(g.gates["build it"])
	drain(a)
	if pr.listOf(a) != pr.Lists[2] {
		t.Fatalf("after the run: %s in %s", a.Status, pr.listOf(a).Name)
	}
	// A running card does not move; a card added to Done is done.
	if d := b.addCard(pr, done, "shipped", ""); d.Status != Done || pr.listOf(d) != done {
		t.Fatalf("added to Done: %s", d.Status)
	}
	// Deleting a list sends its cards to their status's list.
	b.deleteList(pr, backlog)
	if pr.listOf(c) != todo {
		t.Fatalf("after deleting the backlog: %s", pr.listOf(c).Name)
	}
	pr.moveList(done, 0)
	if pr.Lists[0] != done {
		t.Fatal("moveList")
	}
	b.deleteProject(pr)
	if a.Project != 0 || len(b.Projects) != 0 {
		t.Fatal("deleteProject")
	}
}

func TestCardFilter(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	b := newBoard("")
	pr := b.newProject("P", "", "", nil, "")
	bug := pr.Labels[3]
	bug.Name = "Bug"
	x := &Task{Title: "Fix the login", Labels: []int{bug.ID}, Members: []string{"m1"}, Due: now.Add(time.Hour)}
	y := &Task{Title: "Write docs", Due: now.Add(-time.Hour)}
	z := &Task{Title: "Idle"}
	var f cardFilter
	match := func() (out []string) {
		for _, t := range []*Task{x, y, z} {
			if f.matches(pr, t, now) {
				out = append(out, t.Title)
			}
		}
		return out
	}
	if got := match(); len(got) != 3 || f.active() {
		t.Fatal(got)
	}
	f.Query = "bug" // a label's name
	if got := match(); !slices.Equal(got, []string{"Fix the login"}) {
		t.Fatal(got)
	}
	f = cardFilter{Due: "overdue"}
	if got := match(); !slices.Equal(got, []string{"Write docs"}) {
		t.Fatal(got)
	}
	f = cardFilter{Members: map[string]bool{"": true}}
	if got := match(); !slices.Equal(got, []string{"Write docs", "Idle"}) {
		t.Fatal(got)
	}
	f = cardFilter{Labels: map[int]bool{bug.ID: true}, Due: "soon"}
	if got := match(); !slices.Equal(got, []string{"Fix the login"}) {
		t.Fatal(got)
	}
	x.DueDone = true
	if x.dueState(now) != "done" {
		t.Fatal(x.dueState(now))
	}
	x.Checklists = []*Checklist{{Items: []*CheckItem{{Done: true}, {}}}}
	if d, a := x.checked(); d != 1 || a != 2 {
		t.Fatal(d, a)
	}
}

// openBotFixture is a database shaped as OpenBot's.
func openBotFixture(t *testing.T) string {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("no sqlite3")
	}
	path := filepath.Join(t.TempDir(), "openbot.db")
	sql := `
create table projection_agents (agent_id text primary key, thread_id text, model text not null, updated_at text, sort_order integer not null, agent_json text not null, last_event_sequence integer not null);
create table projection_channels (channel_id text primary key, channel_json text not null);
create table projection_channel_tasks (task_id text primary key, channel_id text not null, task_json text not null);
create table projection_channel_messages (channel_id text not null, message_id text not null, sequence integer not null, message_json text not null, primary key(channel_id, message_id));
insert into projection_agents values ('a1', null, 'claude-opus-5-5', null, 1, '{"id":"a1","name":"Ada Lovelace","provider":"claude","workspacePath":"/home/u/OpenBot/Agents/agent-a1","avatarHue":245}', 1);
insert into projection_agents values ('a2', null, 'gpt-6.2', null, 0, '{"id":"a2","name":"Alan Turing","provider":"codex","workspacePath":"/home/u/OpenBot/Agents/agent-a2","avatarHue":30}', 1);
insert into projection_channels values ('c1', '{"name":"WEB","members":[{"agentId":"a1"},{"agentId":"a2"}],"leadAgentId":"a2","archived":false,"icon":{"hue":245}}');
insert into projection_channel_tasks values ('t1', 'c1', '{"ownerAgentId":"a2","instruction":"@[Alan Turing](agent:a2) check the last MR\nmore","state":"completed","dependencies":[],"error":null,"parentTaskId":null}');
insert into projection_channel_tasks values ('t2', 'c1', '{"ownerAgentId":"a1","instruction":"deploy","state":"running","dependencies":["t1"],"error":null,"parentTaskId":"t1"}');
insert into projection_channel_messages values ('c1', 'm1', 1, '{"taskId":"t1","superseded":false,"author":{"kind":"member","name":"Sam"},"message":{"createdAt":"2026-12-03T15:00:00.000Z","text":"check it"}}');
insert into projection_channel_messages values ('c1', 'm2', 2, '{"taskId":"t1","superseded":false,"author":{"kind":"agent","name":"Alan Turing"},"message":{"createdAt":"2026-12-03T15:05:00.000Z","text":"MR !12 is open","trace":{"tokens":1200,"costUsd":0.25}}}');
`
	if out, err := exec.Command("sqlite3", path, sql).CombinedOutput(); err != nil {
		t.Fatalf("sqlite3: %v %s", err, out)
	}
	return path
}

func TestReadOpenBot(t *testing.T) {
	path := openBotFixture(t)
	w := newWatcher()
	o := readOpenBot(w, path)
	if o.Err != "" {
		t.Fatal(o.Err)
	}
	if len(o.Agents) != 2 || o.Agents[0].Name != "Alan Turing" || o.agent("a1").Hue != 245 || o.agent("a1").Provider != "claude" {
		t.Fatalf("agents %+v", o.Agents[0])
	}
	ch := o.channel("c1")
	if ch == nil || ch.Name != "WEB" || !slices.Equal(ch.Members, []string{"a1", "a2"}) || ch.Lead != "a2" {
		t.Fatalf("channel %+v", ch)
	}
	if len(o.Tasks) != 2 {
		t.Fatalf("tasks %d", len(o.Tasks))
	}
	var t1, t2 *obTask
	for _, x := range o.Tasks {
		if x.ID == "t1" {
			t1 = x
		} else {
			t2 = x
		}
	}
	if t1.Messages != 2 || t1.Tokens != 1200 || t1.CostUSD != 0.25 || t1.Created.IsZero() || !t1.Updated.After(t1.Created) {
		t.Fatalf("t1 %+v", t1)
	}
	if obTitle(t1) != "@Alan Turing check the last MR" || obStatus(t1.State) != Done || obStatus(t2.State) != Running {
		t.Fatalf("title %q", obTitle(t1))
	}
	if !slices.Equal(t2.Deps, []string{"t1"}) || t2.Parent != "t1" {
		t.Fatalf("t2 %+v", t2)
	}
	if a := o.agentOfDir("/home/u/OpenBot/Agents/agent-a1/sub"); a == nil || a.ID != "a1" {
		t.Fatal("agentOfDir")
	}
	msgs, err := readOpenBotMessages(w, path, "t1")
	if err != nil || len(msgs) != 2 || !msgs[1].Agent || msgs[1].Author != "Alan Turing" {
		t.Fatalf("messages %v %+v", err, msgs)
	}

	// The reader reads again only on a change.
	r := &openBotReader{w: w, path: path}
	if _, changed := r.read(); !changed {
		t.Fatal("first read")
	}
	if _, changed := r.read(); changed {
		t.Fatal("unchanged")
	}
	r.path = filepath.Join(t.TempDir(), "none.db")
	if o, changed := r.read(); o != nil || !changed {
		t.Fatal("gone")
	}
}

// TestReadOpenBotLive reads a real OpenBot database, given by
// OPENBOT_LIVE_DB, and prints a summary.
func TestReadOpenBotLive(t *testing.T) {
	path := os.Getenv("OPENBOT_LIVE_DB")
	if path == "" {
		t.Skip("OPENBOT_LIVE_DB not set")
	}
	o := readOpenBot(newWatcher(), path)
	if o.Err != "" {
		t.Fatal(o.Err)
	}
	for _, ch := range o.Channels {
		n := 0
		for _, x := range o.Tasks {
			if x.Channel == ch.ID {
				n++
			}
		}
		t.Logf("channel %s: %d members, %d tasks", ch.Name, len(ch.Members), n)
	}
	t.Logf("%d agents, %d tasks", len(o.Agents), len(o.Tasks))
}

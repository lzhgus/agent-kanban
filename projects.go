package main

// A project's board, in the manner of Trello: lists of cards, labels, the
// OpenBot agents who are its members and, linked to one of OpenBot's
// channels, that channel's tasks beside the board's own. The home board
// ("All agents") shows every task by status, as before.
//
// A card is a Task. Lists either follow a status (To Do, Running, Review,
// Done), so a card moves as its agent works, or are lists of your own: a
// card dragged into one stays there until its agent's status changes.

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Project is a board.
type Project struct {
	ID      int
	Name    string
	Color   string   // a key of boardColors
	Dir     string   // the folder its new cards' agents work in
	Agents  []string // the OpenBot agents who are its members, by id
	Channel string   // the OpenBot channel it shows the tasks of; "" for none
	Lists   []*List
	Labels  []*Label
	NextID  int // of its lists, labels, checklists and their items
	Created time.Time
}

// List is a column of a board.
type List struct {
	ID     int
	Name   string
	Status Status // the status its cards have, kept as they run; "" for a list of your own
}

// Label is one of a board's colored labels.
type Label struct {
	ID    int
	Name  string
	Color string // a key of labelColors
}

// Checklist is one of a card's checklists.
type Checklist struct {
	ID    int
	Title string
	Items []*CheckItem
}

// CheckItem is an item of a checklist.
type CheckItem struct {
	ID   int
	Text string
	Done bool
}

// Comment is a note on a card, in its activity.
type Comment struct {
	At   time.Time
	Text string
}

// The colors a board and a label can take, Trello's, in the board's tone.
var (
	boardColors = []string{"lime", "green", "sky", "blue", "purple", "pink", "orange", "red", "slate"}
	labelColors = []string{"green", "yellow", "orange", "red", "purple", "blue", "sky", "lime", "pink", "slate"}
)

// statusLists are a new board's lists.
var statusLists = []struct {
	name   string
	status Status
}{{"To Do", Todo}, {"Doing", Running}, {"Review", Review}, {"Done", Done}}

// newProject makes a board with the lists that follow the statuses and
// Trello's six labels, unnamed.
func (b *board) newProject(name, color, dir string, agents []string, channel string) *Project {
	b.NextProjectID++
	pr := &Project{ID: b.NextProjectID, Name: cmp.Or(strings.TrimSpace(name), "Untitled board"), Color: cmp.Or(color, boardColors[0]),
		Dir: dir, Agents: agents, Channel: channel, Created: time.Now()}
	for _, l := range statusLists {
		pr.addList(l.name, l.status)
	}
	for _, c := range labelColors[:6] {
		pr.addLabel("", c)
	}
	b.Projects = append(b.Projects, pr)
	return pr
}

func (pr *Project) next() int { pr.NextID++; return pr.NextID }

func (pr *Project) addList(name string, s Status) *List {
	l := &List{ID: pr.next(), Name: cmp.Or(strings.TrimSpace(name), "Untitled list"), Status: s}
	pr.Lists = append(pr.Lists, l)
	return l
}

func (pr *Project) addLabel(name, color string) *Label {
	l := &Label{ID: pr.next(), Name: strings.TrimSpace(name), Color: color}
	pr.Labels = append(pr.Labels, l)
	return l
}

func (pr *Project) list(id int) *List {
	for _, l := range pr.Lists {
		if l.ID == id {
			return l
		}
	}
	return nil
}

func (pr *Project) label(id int) *Label {
	for _, l := range pr.Labels {
		if l.ID == id {
			return l
		}
	}
	return nil
}

func (pr *Project) hasAgent(id string) bool { return slices.Contains(pr.Agents, id) }

// moveList puts a list before the list at index to; len(Lists) for the end.
func (pr *Project) moveList(l *List, to int) {
	from := slices.Index(pr.Lists, l)
	if from < 0 {
		return
	}
	pr.Lists = slices.Delete(pr.Lists, from, from+1)
	if to > from {
		to--
	}
	pr.Lists = slices.Insert(pr.Lists, min(max(to, 0), len(pr.Lists)), l)
}

// boardStatus is the status a card shows as on a board: a queued turn runs,
// a plan and a failure wait for you.
func boardStatus(s Status) Status {
	switch s {
	case Queued:
		return Running
	case Confirm, Failed:
		return Review
	}
	return s
}

// statusList is the list that follows s: the first, else the first list.
func (pr *Project) statusList(s Status) *List {
	for _, l := range pr.Lists {
		if l.Status == s {
			return l
		}
	}
	if len(pr.Lists) > 0 {
		return pr.Lists[0]
	}
	return nil
}

// listOf is the list a card is in: the one it was put in while its status
// is the one it had then, else the list that follows its status.
func (pr *Project) listOf(t *Task) *List {
	s := boardStatus(t.Status)
	if l := pr.list(t.List); l != nil && (l.Status == s || l.Status == "" && t.ListStatus == s) {
		return l
	}
	return pr.statusList(s)
}

// cards are a list's cards, in order.
func (b *board) cards(pr *Project, l *List) []*Task {
	var out []*Task
	for _, t := range b.Tasks {
		if t.Project == pr.ID && !t.Archived && pr.listOf(t) == l {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(x, y *Task) int { return cmp.Or(cmp.Compare(x.Pos, y.Pos), cmp.Compare(x.ID, y.ID)) })
	return out
}

func (b *board) project(id int) *Project {
	for _, pr := range b.Projects {
		if pr.ID == id {
			return pr
		}
	}
	return nil
}

// placeCard puts a card in a list, before the card before; nil for the end.
// Into a list that follows another status, it moves the card there as
// dragging it between the home board's columns does: to Running starts it.
// It reports whether the card went.
func (b *board) placeCard(pr *Project, t *Task, l *List, before *Task) bool {
	if l.Status != "" && l.Status != boardStatus(t.Status) {
		if started(t) {
			return false
		}
		b.move(t, l.Status)
		if boardStatus(t.Status) != l.Status {
			return false // it would not go
		}
	}
	t.Project, t.List, t.ListStatus = pr.ID, l.ID, boardStatus(t.Status)
	cards := slices.DeleteFunc(b.cards(pr, l), func(o *Task) bool { return o == t })
	i := len(cards)
	if before != nil {
		if j := slices.Index(cards, before); j >= 0 {
			i = j
		}
	}
	switch {
	case len(cards) == 0:
		t.Pos = 1
	case i == 0:
		t.Pos = cards[0].Pos - 1
	case i == len(cards):
		t.Pos = cards[i-1].Pos + 1
	default:
		t.Pos = (cards[i-1].Pos + cards[i].Pos) / 2
	}
	b.save()
	return true
}

// addCard files a card at the end of a list, in the board's folder, for the
// agent given. A card added to Review or Done is filed there, unrun; one
// added to the list that runs waits in To Do, for you to start it.
func (b *board) addCard(pr *Project, l *List, title, agent string) *Task {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil
	}
	if l.Status == Running {
		l = pr.statusList(Todo)
	}
	pos := 1.0
	if cards := b.cards(pr, l); len(cards) > 0 {
		pos = cards[len(cards)-1].Pos + 1
	}
	keep := b.dir
	if pr.Dir != "" {
		b.dir = pr.Dir
	}
	t := b.file(firstLine(title), title, cmp.Or(agent, anyAgent), "")
	b.dir = keep
	if l.Status == Review || l.Status == Done {
		t.Status = l.Status
	}
	t.Project, t.List, t.ListStatus, t.Pos = pr.ID, l.ID, boardStatus(t.Status), pos
	b.save()
	b.autopick()
	return t
}

// deleteList takes a list away; its cards go to the list that follows
// their status.
func (b *board) deleteList(pr *Project, l *List) {
	if len(pr.Lists) == 1 {
		return
	}
	pr.Lists = slices.DeleteFunc(pr.Lists, func(o *List) bool { return o == l })
	for _, t := range b.Tasks {
		if t.Project == pr.ID && t.List == l.ID {
			t.List = 0
		}
	}
	b.save()
}

// deleteProject takes a board away; its cards stay on the home board.
func (b *board) deleteProject(pr *Project) {
	b.Projects = slices.DeleteFunc(b.Projects, func(o *Project) bool { return o == pr })
	for _, t := range b.Tasks {
		if t.Project == pr.ID {
			t.Project, t.List = 0, 0
		}
	}
	if b.Current == pr.ID {
		b.Current = 0
	}
	b.save()
}

// ── a card's Trello parts ───────────────────────────────────────────────────

func (t *Task) hasLabel(id int) bool { return slices.Contains(t.Labels, id) }

func (t *Task) toggleLabel(id int) {
	if i := slices.Index(t.Labels, id); i >= 0 {
		t.Labels = slices.Delete(t.Labels, i, i+1)
	} else {
		t.Labels = append(t.Labels, id)
	}
}

func (t *Task) hasMember(id string) bool { return slices.Contains(t.Members, id) }

func (t *Task) toggleMember(id string) {
	if i := slices.Index(t.Members, id); i >= 0 {
		t.Members = slices.Delete(t.Members, i, i+1)
	} else {
		t.Members = append(t.Members, id)
	}
}

// checked counts a card's checklist items, and those done.
func (t *Task) checked() (done, all int) {
	for _, cl := range t.Checklists {
		for _, it := range cl.Items {
			all++
			if it.Done {
				done++
			}
		}
	}
	return done, all
}

func (cl *Checklist) progress() float64 {
	if len(cl.Items) == 0 {
		return 0
	}
	n := 0
	for _, it := range cl.Items {
		if it.Done {
			n++
		}
	}
	return float64(n) / float64(len(cl.Items))
}

// dueState is how a card's due date stands: "" without one, else "done",
// "overdue", "soon" (within a day) or "later".
func (t *Task) dueState(now time.Time) string {
	switch {
	case t.Due.IsZero():
		return ""
	case t.DueDone || t.Status == Done:
		return "done"
	case now.After(t.Due):
		return "overdue"
	case t.Due.Sub(now) < 24*time.Hour:
		return "soon"
	}
	return "later"
}

// ── filters ─────────────────────────────────────────────────────────────────

// cardFilter is what a board shows: Trello's filter of keywords, members,
// labels and due dates. Empty, it shows every card.
type cardFilter struct {
	Query   string
	Members map[string]bool // OpenBot agent ids; "" for cards with none
	Labels  map[int]bool    // label ids; 0 for cards with none
	Due     string          // "", "none", "overdue", "soon", "done"
}

func (f *cardFilter) active() bool {
	return strings.TrimSpace(f.Query) != "" || len(f.Members) > 0 || len(f.Labels) > 0 || f.Due != ""
}

func (f *cardFilter) clear() { *f = cardFilter{} }

// matches reports whether a card shows under the filter: every kind of
// filter set must match, any one of its values.
func (f *cardFilter) matches(pr *Project, t *Task, now time.Time) bool {
	if q := strings.ToLower(strings.TrimSpace(f.Query)); q != "" {
		text := strings.ToLower(t.Title + "\n" + t.Prompt)
		for _, id := range t.Labels {
			if l := pr.label(id); l != nil {
				text += "\n" + strings.ToLower(l.Name)
			}
		}
		if !strings.Contains(text, q) {
			return false
		}
	}
	if len(f.Members) > 0 {
		ok := len(t.Members) == 0 && f.Members[""]
		for _, m := range t.Members {
			ok = ok || f.Members[m]
		}
		if !ok {
			return false
		}
	}
	if len(f.Labels) > 0 {
		ok := len(t.Labels) == 0 && f.Labels[0]
		for _, l := range t.Labels {
			ok = ok || f.Labels[l]
		}
		if !ok {
			return false
		}
	}
	switch d := t.dueState(now); f.Due {
	case "":
	case "none":
		return d == ""
	case "soon":
		return d == "soon"
	default:
		return d == f.Due
	}
	return true
}

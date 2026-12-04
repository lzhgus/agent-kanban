package main

// The project boards' look, after Trello's: lists side by side, cards with
// a cover, labels, badges and their members' faces, a filter, and a card's
// back in a dialog (cardback.go). It keeps the board's own tone: sage
// paper, floating panes, one lime accent.

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	listWidth   = 272
	avatarSize  = 24
	coverHeight = 32
)

var (
	iconClock    = lucide(`<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>`)
	iconText     = lucide(`<path d="M15 18H3"/><path d="M17 6H3"/><path d="M21 12H3"/>`)
	iconComment  = lucide(`<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>`)
	iconCheck    = lucide(`<path d="M21 10.5V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h12.5"/><path d="m9 11 3 3L22 4"/>`)
	iconFilter   = lucide(`<polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/>`)
	iconMore     = lucide(`<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`)
	iconUsers    = lucide(`<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>`)
	iconTag      = lucide(`<path d="M12.586 2.586A2 2 0 0 0 11.172 2H4a2 2 0 0 0-2 2v7.172a2 2 0 0 0 .586 1.414l8.704 8.704a2.426 2.426 0 0 0 3.42 0l6.58-6.58a2.426 2.426 0 0 0 0-3.42z"/><circle cx="7.5" cy="7.5" r=".5" fill="currentColor"/>`)
	iconCalendar = lucide(`<rect width="18" height="18" x="3" y="4" rx="2"/><path d="M16 2v4"/><path d="M8 2v4"/><path d="M3 10h18"/>`)
	iconImage    = lucide(`<rect width="18" height="18" x="3" y="3" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>`)
	iconArchive  = lucide(`<rect width="20" height="5" x="2" y="3" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>`)
	iconLink     = lucide(`<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>`)
	iconHash     = lucide(`<line x1="4" x2="20" y1="9" y2="9"/><line x1="4" x2="20" y1="15" y2="15"/><line x1="10" x2="8" y1="3" y2="21"/><line x1="16" x2="14" y1="3" y2="21"/>`)
	iconSettings = lucide(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
)

// named is one of the board's and the labels' colors, Trello's in tone.
func (p palette) named(name string) ui.Color {
	dark := p.ink == darkPalette.ink
	switch name {
	case "green":
		return pick(dark, "#4bce97", "#4bce97")
	case "yellow":
		return pick(dark, "#e2b203", "#f5cd47")
	case "orange":
		return pick(dark, "#fea362", "#fea362")
	case "red":
		return pick(dark, "#f87168", "#f87168")
	case "purple":
		return pick(dark, "#9f8fef", "#9f8fef")
	case "blue":
		return pick(dark, "#579dff", "#579dff")
	case "sky":
		return pick(dark, "#6cc3e0", "#6cc3e0")
	case "lime":
		return p.lime
	case "pink":
		return pick(dark, "#e774bb", "#e774bb")
	case "slate":
		return pick(dark, "#8c9bab", "#8c9bab")
	}
	return p.pill
}

// onColor is the text that reads on a named color: dark, as Trello's.
var onColor = ui.Hex("#13160f")

// hsl is a color of a hue, in degrees, a saturation and a lightness.
func hsl(h, s, l float64) ui.Color {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	f := func(n float64) float64 {
		k := math.Mod(n+h*12, 12)
		a := s * math.Min(l, 1-l)
		return l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1))
	}
	return ui.RGBA(uint8(f(0)*255), uint8(f(8)*255), uint8(f(4)*255), 1)
}

// initials of a name: its first two words' first letters.
func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		for _, r := range w {
			out = append(out, r)
			break
		}
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

// avatar is an OpenBot agent's face: its initials on its hue.
func avatar(c *ui.Context, p palette, a *obAgent, size float32) ui.Element {
	name, hue := "?", 0
	if a != nil {
		name, hue = a.Name, a.Hue
	}
	e := ui.Box(c).Size(size, size).Shrink(0).Radius(size/2).Background(hsl(float64(hue), 0.55, 0.52)).Center().
		InsetShadow(0, 0, 0, 1.5, p.card).Tooltip(name)
	e.Children(func() {
		ui.Text(c, initials(name)).FontSize(size * 0.4).FontWeight(650).TextColor(ui.Hex("#ffffff"))
	})
	return e
}

// avatars is a row of faces, overlapping as Trello's.
func avatars(c *ui.Context, p palette, o *openBot, ids []string, size float32) {
	if len(ids) == 0 {
		return
	}
	ui.Row(c).Shrink(0).Children(func() {
		for i, id := range ids {
			e := avatar(c.Key("av-"+id), p, o.agent(id), size)
			if i > 0 {
				e.Margin(0, 0, 0, -size/4)
			}
		}
	})
}

// pop is the open state of a popover, by key.
func (bd *board) pop(key string) *bool {
	if bd.pops == nil {
		bd.pops = map[string]*bool{}
	}
	if v := bd.pops[key]; v != nil {
		return v
	}
	v := new(bool)
	bd.pops[key] = v
	return v
}

func (bd *board) filterOf(pr *Project) *cardFilter {
	if bd.filters == nil {
		bd.filters = map[int]*cardFilter{}
	}
	f := bd.filters[pr.ID]
	if f == nil {
		f = &cardFilter{}
		bd.filters[pr.ID] = f
	}
	return f
}

// ── sidebar ─────────────────────────────────────────────────────────────────

// boardsView lists the boards: the home board, and the projects'.
func (bd *board) boardsView(c *ui.Context, p palette) {
	ui.Row(c).Padding(18, 6, 6, 6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "BOARDS").FontSize(10.5).Bold().LetterSpacing(0.8).TextColor(p.muted).Grow(1)
		if button(c, p, "new-board", "", iconPlus, ghost).Label("Create board").Tooltip("Create a board for a project").Clicked() {
			bd.openBoardDialog(nil)
		}
	})
	bd.boardRow(c, p, nil)
	for _, pr := range bd.Projects {
		bd.boardRow(c, p, pr)
	}
}

func (bd *board) boardRow(c *ui.Context, p palette, pr *Project) {
	id, name, n := 0, "Home", 0
	if pr != nil {
		id, name = pr.ID, pr.Name
	}
	for _, t := range bd.Tasks {
		if (pr == nil || t.Project == id) && !t.Archived && t.Status != Done {
			n++
		}
	}
	row := ui.ButtonBase(c.Key(fmt.Sprint("board-", id))).Label(name).FillWidth().Padding(7, 8).Radius(controlRadius).Gap(8).AlignItems(ui.Center)
	switch {
	case bd.Current == id:
		row.Background(p.pane.Alpha(0.75)).Shadow(0, 1, 2, 0, p.ink.Alpha(0.06))
	case row.Hovered():
		row.Background(p.ink.Alpha(0.05))
	}
	if row.Clicked() {
		bd.showBoard(id)
	}
	row.Children(func() {
		if pr == nil {
			ui.Icon(c, iconKanban).Size(12, 12).TextColor(p.muted).Margin(0, 2)
		} else {
			ui.Box(c).Size(14, 14).Radius(4).Background(p.named(pr.Color))
		}
		ui.Text(c, name).FontSize(13).FontWeight(500).Grow(1).MaxLines(1).Shrink(1).MinWidth(0)
		if pr != nil && pr.Channel != "" {
			ui.Icon(c, iconLink).Size(11, 11).TextColor(p.muted).Tooltip("Linked to an OpenBot channel")
		}
		ui.Text(c, fmt.Sprint(n)).FontSize(11).TextColor(p.muted).FontFeatures("tnum")
	})
}

// showBoard shows a board: a project's, or 0 for the home board.
func (bd *board) showBoard(id int) {
	if bd.Current != id {
		bd.selected, bd.selectedSession, bd.cardOpen, bd.obOpen = nil, "", nil, ""
	}
	bd.Current = id
	if id != 0 {
		bd.filter = ""
	}
	bd.save()
}

// ── a project's board ───────────────────────────────────────────────────────

func (bd *board) projectPane(c *ui.Context, p palette, pr *Project) {
	f := bd.filterOf(pr)
	pane(ui.Column(c.Key(fmt.Sprint("project-", pr.ID))).Grow(1).MinWidth(0), p).Children(func() {
		ui.Row(c).Height(titleBarHeight).Shrink(0).Padding(0, 12, 0, 16).Gap(10).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Box(c).Size(18, 18).Radius(5).Background(p.named(pr.Color))
			name := pr.Name
			if ui.EditableText(c.Key("board-name"), &name).FontSize(15).Bold().Label("Board name").Changed() && strings.TrimSpace(name) != "" {
				pr.Name = strings.TrimSpace(name)
				bd.save()
			}
			if ch := bd.openbot.channel(pr.Channel); ch != nil {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Padding(3, 8).Radius(controlRadius).Background(hsl(float64(ch.Hue), 0.5, 0.5).Alpha(0.16)).
					Tooltip("Shows the tasks of OpenBot's #" + ch.Name + " channel, read-only").Children(func() {
					ui.Icon(c, iconHash).Size(11, 11).TextColor(p.muted)
					ui.Text(c, ch.Name).FontSize(11.5).FontWeight(600)
				})
			} else if pr.Channel != "" && bd.openbot != nil {
				pill(c, "Channel missing", p.amber)
			}
			avatars(c, p, bd.openbot, pr.Agents, 26)
			ui.Box(c).Grow(1)
			ui.SearchField(c.Key("search"), &f.Query).Placeholder("Search cards").Label("Search cards").Width(200)
			fb := button(c, p, "filter", filterLabel(f), iconFilter, ghost).Label("Filter cards")
			if f.active() {
				fb.Background(p.lime.Alpha(0.35))
			}
			if fb.Clicked() {
				*bd.pop("filter") = !*bd.pop("filter")
			}
			ui.Popover(c, fb, bd.pop("filter"), func() { bd.filterPanel(c, p, pr, f) })
			mb := button(c, p, "board-menu", "", iconMore, ghost).Label("Board menu").Tooltip("Board settings")
			if mb.Clicked() {
				*bd.pop("board-menu") = !*bd.pop("board-menu")
			}
			ui.Popover(c, mb, bd.pop("board-menu"), func() {
				ui.Column(c).Width(200).Gap(2).Children(func() {
					if button(c, p, "edit-board", "Edit board…", iconSettings, ghost).FillWidth().Clicked() {
						*bd.pop("board-menu") = false
						bd.openBoardDialog(pr)
					}
					if button(c, p, "delete-board", "Delete board", iconTrash, ghost).FillWidth().TextColor(p.red).
						Tooltip("Its cards stay, on the home board").Clicked() {
						*bd.pop("board-menu") = false
						bd.deleteProject(pr)
					}
				})
			})
		})
		if bd.openbot != nil && bd.openbot.Err != "" {
			ui.Text(c, "OpenBot: "+bd.openbot.Err).FontSize(11).TextColor(p.amber).Padding(0, 16, 6, 16)
		}
		ui.ScrollHorizontal(c.Key("lists")).Grow(1).MinHeight(0).Gap(10).Padding(4, 12, 12, 12).AlignItems(ui.Start).Children(func() {
			for _, l := range pr.Lists {
				bd.listView(c, p, pr, l, f)
			}
			bd.addListView(c, p, pr)
		})
	})
}

func filterLabel(f *cardFilter) string {
	n := len(f.Members) + len(f.Labels)
	if f.Due != "" {
		n++
	}
	if strings.TrimSpace(f.Query) != "" {
		n++
	}
	if n == 0 {
		return "Filter"
	}
	return fmt.Sprintf("Filter · %d", n)
}

// filterPanel is Trello's filter: members, due dates and labels.
func (bd *board) filterPanel(c *ui.Context, p palette, pr *Project, f *cardFilter) {
	ui.Column(c).Width(280).Gap(6).Padding(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Filter").FontSize(13).Bold().Grow(1)
			if buttonIf(c, p, "clear-filter", "Clear", nil, ghost, !f.active()).Clicked() {
				f.clear()
			}
		})
		section := func(s string) {
			ui.Text(c, s).FontSize(10.5).Bold().LetterSpacing(0.6).TextColor(p.muted).Padding(8, 0, 2, 0)
		}
		section("MEMBERS")
		check := func(key, label string, on bool, set func(bool), lead func()) {
			v := on
			ui.Row(c.Key(key)).Gap(8).AlignItems(ui.Center).Children(func() {
				if ui.Checkbox(c, &v, "").Label(label).Changed() {
					set(v)
				}
				if lead != nil {
					lead()
				}
				ui.Text(c, label).FontSize(12.5).MaxLines(1)
			})
		}
		if f.Members == nil {
			f.Members = map[string]bool{}
		}
		if f.Labels == nil {
			f.Labels = map[int]bool{}
		}
		setM := func(id string) func(bool) {
			return func(v bool) {
				if v {
					f.Members[id] = true
				} else {
					delete(f.Members, id)
				}
			}
		}
		check("m-none", "No members", f.Members[""], setM(""), func() {
			ui.Box(c).Size(20, 20).Radius(10).Background(p.pill).Center().Children(func() {
				ui.Icon(c, iconUsers).Size(11, 11).TextColor(p.muted)
			})
		})
		for _, id := range pr.Agents {
			a := bd.openbot.agent(id)
			name := id
			if a != nil {
				name = a.Name
			}
			check("m-"+id, name, f.Members[id], setM(id), func() { avatar(c, p, a, 20) })
		}
		section("DUE DATE")
		for _, d := range []struct{ key, label string }{{"none", "No dates"}, {"overdue", "Overdue"}, {"soon", "Due in the next day"}, {"done", "Marked complete"}} {
			check("d-"+d.key, d.label, f.Due == d.key, func(v bool) {
				if v {
					f.Due = d.key
				} else {
					f.Due = ""
				}
			}, nil)
		}
		section("LABELS")
		setL := func(id int) func(bool) {
			return func(v bool) {
				if v {
					f.Labels[id] = true
				} else {
					delete(f.Labels, id)
				}
			}
		}
		check("l-none", "No labels", f.Labels[0], setL(0), nil)
		for _, l := range pr.Labels {
			check(fmt.Sprint("l-", l.ID), cmpOr(l.Name, capitalize(l.Color)), f.Labels[l.ID], setL(l.ID), func() {
				ui.Box(c).Size(28, 14).Radius(4).Background(p.named(l.Color))
			})
		}
	})
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func cmpOr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// listView is a list: its header, its cards, and Trello's "Add a card".
func (bd *board) listView(c *ui.Context, p palette, pr *Project, l *List, f *cardFilter) {
	cards := bd.cards(pr, l)
	now := time.Now()
	shown := slices.DeleteFunc(slices.Clone(cards), func(t *Task) bool { return !f.matches(pr, t, now) })
	var obs []*obTask
	var sessions []*Session
	if l.Status != "" && pr.statusList(l.Status) == l {
		obs = bd.channelTasks(pr, l.Status, f)
		sessions = bd.projectSessions(pr, l.Status, f)
	}
	col := ui.Column(c.Key(fmt.Sprint("list-", l.ID))).Width(listWidth).Shrink(0).MaxHeight(10000).Padding(8, 6, 6, 6).Gap(6).Radius(12).Background(p.column)
	over := false
	switch v, _ := ui.DragOver[any](col); v := v.(type) {
	case *Task:
		over = pr.listOf(v) != l
	case *List:
		over = v != l
	}
	if over {
		col.Background(p.lime.Alpha(0.16)).Border(1, p.brand.Alpha(0.5)).BorderStyle(ui.BorderDashed)
	}
	switch v, _ := ui.Drop[any](col); v := v.(type) {
	case *Task:
		bd.placeCard(pr, v, l, nil)
	case *List:
		pr.moveList(v, slices.Index(pr.Lists, l))
		bd.save()
	}
	if col.Dragging() {
		col.Opacity(0.4)
	}
	col.Children(func() {
		head := ui.Row(c.Key("head")).Gap(6).AlignItems(ui.Center).Padding(2, 4, 2, 6).Drag(l).Cursor(ui.CursorGrab)
		head.Children(func() {
			if l.Status != "" {
				ui.Row(c).Tooltip("Follows " + strings.ToLower(string(l.Status)) + ": cards move here as their agent is " + statusHint[l.Status]).Children(func() {
					statusDot(c, p.status(l.Status), false)
				})
			}
			name := l.Name
			if ui.EditableText(c.Key("list-name"), &name).FontSize(13).Bold().Label("List name").Grow(1).Shrink(1).MinWidth(0).Changed() && strings.TrimSpace(name) != "" {
				l.Name = strings.TrimSpace(name)
				bd.save()
			}
			count := fmt.Sprint(len(shown) + len(obs) + len(sessions))
			if len(shown) != len(cards) {
				count = fmt.Sprintf("%d/%d", len(shown), len(cards))
			}
			ui.Text(c, count).FontSize(11.5).TextColor(p.muted).FontFeatures("tnum")
			key := fmt.Sprint("list-menu-", l.ID)
			mb := button(c, p, "list-menu", "", iconMore, ghost).Label("List actions")
			if mb.Clicked() {
				*bd.pop(key) = !*bd.pop(key)
			}
			ui.Popover(c, mb, bd.pop(key), func() { bd.listMenu(c, p, pr, l, key) })
		})
		ui.Scroll(c).Grow(1).Shrink(1).MinHeight(0).Gap(8).Padding(2).Children(func() {
			for _, t := range shown {
				bd.trelloCard(c, p, pr, l, t)
			}
			for _, s := range sessions {
				bd.sessionCardView(c, p, s)
			}
			for _, ot := range obs {
				bd.obCard(c, p, pr, ot)
			}
			if bd.addingTo == l.ID {
				bd.addCardView(c, p, pr, l)
			}
		})
		if bd.addingTo != l.ID {
			add := ui.ButtonBase(c.Key("add-card")).Label("Add a card").FillWidth().Padding(7, 8).Radius(controlRadius).Gap(6).AlignItems(ui.Center)
			if add.Hovered() {
				add.Background(p.ink.Alpha(0.06))
			}
			if add.Clicked() {
				bd.addingTo, bd.cardText = l.ID, ""
			}
			add.Children(func() {
				ui.Icon(c, iconPlus).Size(14, 14).TextColor(p.muted)
				ui.Text(c, "Add a card").FontSize(12.5).TextColor(p.muted)
			})
		}
	})
}

func (bd *board) listMenu(c *ui.Context, p palette, pr *Project, l *List, key string) {
	ui.Column(c).Width(240).Gap(4).Padding(4).Children(func() {
		ui.Text(c, "List actions").FontSize(13).Bold().Padding(0, 0, 4, 0)
		ui.Text(c, "Follows status").FontSize(11).TextColor(p.muted)
		opts := []string{"None: a list of your own", string(Todo), string(Running), string(Review), string(Done)}
		cur := opts[0]
		if l.Status != "" {
			cur = string(l.Status)
		}
		if ui.Select(c.Key("follows"), &cur, opts).Label("Follows status").FillWidth().Changed() {
			if cur == opts[0] {
				l.Status = ""
			} else {
				l.Status = Status(cur)
			}
			bd.save()
		}
		i := slices.Index(pr.Lists, l)
		ui.Row(c).Gap(4).Children(func() {
			if buttonIf(c, p, "move-left", "Move left", nil, ghost, i == 0).Clicked() {
				pr.moveList(l, i-1)
				bd.save()
			}
			if buttonIf(c, p, "move-right", "Move right", nil, ghost, i == len(pr.Lists)-1).Clicked() {
				pr.moveList(l, i+2)
				bd.save()
			}
		})
		if buttonIf(c, p, "delete-list", "Delete list", iconTrash, ghost, len(pr.Lists) == 1).TextColor(p.red).FillWidth().
			Tooltip("Its cards go to the list that follows their status").Clicked() {
			*bd.pop(key) = false
			bd.deleteList(pr, l)
		}
	})
}

// addCardView is Trello's composer at a list's foot: Enter adds the card and
// keeps the composer open for the next, Escape closes it.
func (bd *board) addCardView(c *ui.Context, p palette, pr *Project, l *List) {
	if bd.cardAgent == "" {
		bd.cardAgent = anyAgent
	}
	add := func(text string) {
		if t := bd.addCard(pr, l, text, bd.cardAgent); t != nil {
			bd.cardText = ""
		}
	}
	ui.Column(c.Key("add-card-form")).Gap(8).Children(func() {
		ui.TextArea(c.Key("card-text"), &bd.cardText).Lines(2, 6).AutoFocus().Placeholder("Enter a title or paste a request…").Label("Card title").
			Radius(10).Background(p.card).
			OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					add(k.Text())
					k.SetText("")
					return true
				case k.Key == ui.KeyEscape:
					bd.addingTo = 0
					return true
				}
				return false
			})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if buttonIf(c, p, "add-card-go", "Add card", nil, primary, strings.TrimSpace(bd.cardText) == "").Clicked() {
				add(bd.cardText)
			}
			if button(c, p, "add-card-cancel", "", iconX, ghost).Label("Cancel").Clicked() {
				bd.addingTo = 0
			}
			ui.Box(c).Grow(1)
			ui.Select(c.Key("card-agent"), &bd.cardAgent, agentChoices).Label("Agent").Width(100).Tooltip("The agent that works on it")
		})
	})
}

// addListView is Trello's "Add another list".
func (bd *board) addListView(c *ui.Context, p palette, pr *Project) {
	col := ui.Column(c.Key("add-list")).Width(listWidth).Shrink(0).Padding(8).Gap(8).Radius(12).Background(p.column.Alpha(0.6))
	col.Children(func() {
		if !bd.addingList {
			add := ui.ButtonBase(c.Key("add-list-btn")).Label("Add another list").FillWidth().Padding(6, 6).Radius(controlRadius).Gap(6).AlignItems(ui.Center)
			if add.Hovered() {
				add.Background(p.ink.Alpha(0.05))
			}
			if add.Clicked() {
				bd.addingList, bd.listText = true, ""
			}
			add.Children(func() {
				ui.Icon(c, iconPlus).Size(14, 14).TextColor(p.muted)
				ui.Text(c, "Add another list").FontSize(12.5).FontWeight(500).TextColor(p.muted)
			})
			return
		}
		add := func() {
			if strings.TrimSpace(bd.listText) != "" {
				pr.addList(bd.listText, "")
				bd.listText = ""
				bd.save()
			}
		}
		if ui.TextInput(c.Key("list-text"), &bd.listText).AutoFocus().Placeholder("Enter list name…").Label("List name").Submitted() {
			add()
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if buttonIf(c, p, "add-list-go", "Add list", nil, primary, strings.TrimSpace(bd.listText) == "").Clicked() {
				add()
			}
			if button(c, p, "add-list-cancel", "", iconX, ghost).Label("Cancel").Clicked() {
				bd.addingList = false
			}
		})
	})
}

// ── cards ───────────────────────────────────────────────────────────────────

// trelloCard is a card's front: cover, labels, title, badges and members.
func (bd *board) trelloCard(c *ui.Context, p palette, pr *Project, l *List, t *Task) {
	e := card(ui.Column(c.Key(t)).Label(t.Title), p, bd.cardOpen == t || bd.selected == t).Padding(0).Gap(0).Clip()
	if !started(t) {
		e.Drag(t)
	}
	if v, ok := ui.DragOver[*Task](e); ok && v != t {
		e.InsetShadow(0, 2, 0, 0, p.brand) // it would go above this card
	}
	if v, ok := ui.Drop[*Task](e); ok && v != t {
		bd.placeCard(pr, v, l, t)
	}
	if e.Clicked() {
		bd.openCard(t)
	}
	e.Children(func() {
		if t.Cover != "" {
			ui.Box(c).FillWidth().Height(coverHeight).Background(p.named(t.Cover))
		}
		ui.Column(c).Padding(9, 11, 9, 11).Gap(6).Children(func() {
			if len(t.Labels) > 0 {
				ui.Row(c).Gap(4).Wrap().Children(func() {
					for _, id := range t.Labels {
						if lb := pr.label(id); lb != nil {
							labelChip(c.Key(fmt.Sprint("lb-", id)), p, lb, true)
						}
					}
				})
			}
			ui.Text(c, t.Title).FontSize(13).FontWeight(560).Wrap().MaxLines(3)
			if t.Note != "" && started(t) {
				ui.Text(c, "◆ "+t.Note).FontSize(11.5).TextColor(p.brand).MaxLines(2).Wrap()
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				agentLabel(c, p, t.Agent, t.Status == Running)
				if s := cardPill(t); s != "" {
					pill(c, s, p.status(t.Status))
				}
				if t.Unread {
					ui.Box(c).Size(7, 7).Radius(4).Background(p.amber).Tooltip("Waiting for you: ⌘J opens the next")
				}
				dueBadge(c, p, t)
				if strings.TrimSpace(t.Prompt) != strings.TrimSpace(t.Title) {
					ui.Icon(c, iconText).Size(13, 13).TextColor(p.muted).Tooltip("This card has a description")
				}
				if n := len(t.Comments); n > 0 {
					badge(c, p, iconComment, fmt.Sprint(n), "Comments", ui.Transparent, p.muted)
				}
				if d, all := t.checked(); all > 0 {
					bg, fg := ui.Transparent, p.muted
					if d == all {
						bg, fg = p.named("green"), onColor
					}
					badge(c, p, iconCheck, fmt.Sprintf("%d/%d", d, all), "Checklist items", bg, fg)
				}
				if ch := t.Changes; ch.Files > 0 {
					diffStat(c, p, ch.Added, ch.Deleted)
				}
				ui.Box(c).Grow(1)
				avatars(c, p, bd.openbot, t.Members, avatarSize)
			})
			if t.Err != "" {
				ui.Text(c, t.Err).FontSize(11).TextColor(p.red).Wrap().MaxLines(2)
			}
		})
	})
}

// cardPill names what a card waits on, if anything.
func cardPill(t *Task) string {
	switch {
	case t.Question != nil && !started(t):
		return "Question"
	case t.Status == Queued:
		return "Queued"
	case t.rev != nil:
		return "AI review"
	case t.Status == Confirm:
		return "Plan"
	case t.Status == Failed:
		return "Failed"
	case t.Lead:
		return "Lead"
	}
	return ""
}

func labelChip(c *ui.Context, p palette, l *Label, small bool) ui.Element {
	e := ui.Row(c).Radius(4).Background(p.named(l.Color)).AlignItems(ui.Center).Tooltip(cmpOr(l.Name, capitalize(l.Color)))
	if l.Name == "" {
		if small {
			return e.Size(40, 8)
		}
		return e.Size(48, 28)
	}
	if small {
		e.Height(16).Padding(0, 6)
	} else {
		e.Height(28).Padding(0, 10)
	}
	e.Children(func() {
		fs := float32(11)
		if !small {
			fs = 12.5
		}
		ui.Text(c, l.Name).FontSize(fs).FontWeight(600).TextColor(onColor).MaxLines(1)
	})
	return e
}

func badge(c *ui.Context, p palette, icon *ui.SVG, text, tip string, bg, fg ui.Color) ui.Element {
	e := ui.Row(c).Gap(4).AlignItems(ui.Center).Padding(1, 4).Radius(4).Background(bg).Tooltip(tip)
	e.Children(func() {
		ui.Icon(c, icon).Size(12, 12).TextColor(fg)
		ui.Text(c, text).FontSize(11).TextColor(fg).FontFeatures("tnum")
	})
	return e
}

func dueText(d time.Time) string {
	if d.Year() != time.Now().Year() {
		return d.Format("Jan 2, 2006")
	}
	return d.Format("Jan 2")
}

func dueBadge(c *ui.Context, p palette, t *Task) {
	st := t.dueState(time.Now())
	if st == "" {
		return
	}
	bg, fg, tip := ui.Transparent, p.muted, "Due "+dueText(t.Due)
	switch st {
	case "done":
		bg, fg, tip = p.named("green"), onColor, "This card is complete"
	case "overdue":
		bg, fg, tip = p.named("red"), onColor, "This card is past due"
	case "soon":
		bg, fg, tip = p.named("yellow"), onColor, "This card is due soon"
	}
	badge(c, p, iconClock, dueText(t.Due), tip, bg, fg)
}

// ── OpenBot on a board ──────────────────────────────────────────────────────

// channelTasks are the linked channel's tasks a status list shows.
func (bd *board) channelTasks(pr *Project, s Status, f *cardFilter) []*obTask {
	if pr.Channel == "" || bd.openbot == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(f.Query))
	var out []*obTask
	for _, t := range bd.openbot.Tasks {
		if t.Channel != pr.Channel || obStatus(t.State) != s {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(plainMentions(t.Instruction)), q) {
			continue
		}
		if len(f.Members) > 0 && !f.Members[t.Owner] {
			continue
		}
		if len(f.Labels) > 0 && !f.Labels[0] || f.Due != "" && f.Due != "none" {
			continue // they have no labels or dates
		}
		out = append(out, t)
	}
	slices.SortFunc(out, func(x, y *obTask) int { return y.Updated.Compare(x.Updated) })
	return out
}

// projectSessions are the sessions of the board's agents, run in their
// OpenBot workspaces, that a status list shows.
func (bd *board) projectSessions(pr *Project, s Status, f *cardFilter) []*Session {
	if len(pr.Agents) == 0 || bd.openbot == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(f.Query))
	var out []*Session
	for _, sess := range bd.sessions {
		a := bd.openbot.agentOfDir(sess.Dir)
		if a == nil || !pr.hasAgent(a.ID) || boardStatus(bd.sessionStatus(sess)) != s {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(sess.Title), q) || len(f.Members) > 0 && !f.Members[a.ID] {
			continue
		}
		if len(f.Labels) > 0 && !f.Labels[0] || f.Due != "" && f.Due != "none" {
			continue
		}
		out = append(out, sess)
	}
	return out
}

// obCard is the front of an OpenBot task: read-only, it moves as OpenBot
// works on it.
func (bd *board) obCard(c *ui.Context, p palette, pr *Project, t *obTask) {
	e := card(ui.Column(c.Key("ob-"+t.ID)).Label(obTitle(t)), p, bd.obOpen == t.ID)
	if e.Clicked() {
		bd.openObTask(t.ID)
	}
	e.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ch := bd.openbot.channel(t.Channel)
			hue := 0
			name := "OpenBot"
			if ch != nil {
				hue, name = ch.Hue, "#"+ch.Name
			}
			if t.State == "running" {
				statusDot(c, p.brand, true)
			} else {
				ui.Box(c).Size(7, 7).Radius(3.5).Background(hsl(float64(hue), 0.55, 0.5))
			}
			ui.Text(c, name).FontSize(11.5).FontWeight(500).TextColor(p.muted)
			ui.Box(c).Grow(1)
			if !t.Updated.IsZero() {
				ui.Text(c, ago(t.Updated)).FontSize(11).TextColor(p.muted).FontFeatures("tnum")
			}
		})
		ui.Text(c, obTitle(t)).FontSize(13).FontWeight(560).Wrap().MaxLines(3)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
			if t.State != "" {
				pill(c, t.State, p.status(obStatus(t.State)))
			}
			if t.Messages > 0 {
				badge(c, p, iconComment, fmt.Sprint(t.Messages), "Messages in OpenBot", ui.Transparent, p.muted)
			}
			if t.Tokens > 0 {
				ui.Text(c, tokens(t.Tokens)+" tok"+cost(t.CostUSD)).FontSize(11).Font("monospace").TextColor(p.muted)
			}
			ui.Box(c).Grow(1)
			ui.Row(c).Tooltip("From OpenBot: read-only").Children(func() { ui.Icon(c, iconEye).Size(11, 11).TextColor(p.muted) })
			if t.Owner != "" {
				avatars(c, p, bd.openbot, []string{t.Owner}, avatarSize)
			}
		})
		if t.Error != "" {
			ui.Text(c, t.Error).FontSize(11).TextColor(p.red).Wrap().MaxLines(2)
		}
	})
}

// ── creating and editing a board ────────────────────────────────────────────

func (bd *board) openBoardDialog(pr *Project) {
	bd.boardDialog, bd.boardEdit = true, pr
	bd.bdAgents = map[string]bool{}
	if pr == nil {
		bd.bdName, bd.bdColor, bd.bdDir, bd.bdChannel = "", boardColors[len(bd.Projects)%len(boardColors)], bd.dir, ""
		return
	}
	bd.bdName, bd.bdColor, bd.bdDir, bd.bdChannel = pr.Name, pr.Color, pr.Dir, pr.Channel
	for _, id := range pr.Agents {
		bd.bdAgents[id] = true
	}
}

func (bd *board) boardDialogView(c *ui.Context, p palette) {
	ui.DialogBase(c.Key("board-dialog"), &bd.boardDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(p.ink.Alpha(0.35))
		panel.Width(520).Padding(20).Gap(14).Radius(14).Background(p.pane).Shadow(0, 24, 48, -12, p.ink.Alpha(0.3))
		title := "Create board"
		if bd.boardEdit != nil {
			title = "Edit board"
		}
		ui.Text(c, title).FontSize(16).Bold()
		// A preview, as Trello's.
		ui.Column(c).Height(84).Radius(10).Background(p.named(bd.bdColor).Alpha(0.35)).Padding(12).Gap(6).Children(func() {
			ui.Text(c, cmpOr(bd.bdName, "Board title")).FontSize(13).Bold()
			ui.Row(c).Gap(6).Children(func() {
				for range 3 {
					ui.Box(c).Width(64).Height(34).Radius(6).Background(p.pane.Alpha(0.8))
				}
			})
		})
		ui.Field(c, "Board title", func() {
			ui.TextInput(c.Key("bd-name"), &bd.bdName).AutoFocus().Placeholder("e.g. Marketing site")
		})
		ui.Field(c, "Color", func() {
			ui.Row(c).Gap(6).Children(func() {
				for _, col := range boardColors {
					sw := ui.ButtonBase(c.Key("bd-color-"+col)).Label(col).Size(34, 26).Radius(6).Background(p.named(col))
					if bd.bdColor == col {
						sw.InsetShadow(0, 0, 0, 2, p.ink)
					}
					if sw.Clicked() {
						bd.bdColor = col
					}
				}
			})
		})
		ui.Field(c, "Folder its agents work in", func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if button(c, p, "bd-choose-dir", "", iconFolder, ghost).Label("Choose folder").Clicked() {
					bd.chooseFolder(bd.bdDir, func(dir string) { bd.bdDir = dir })
				}
				ui.TextInput(c.Key("bd-dir"), &bd.bdDir).Placeholder("~/workspaces/project").Grow(1).Font("monospace").FontSize(12)
			})
		})
		o := bd.openbot
		if o == nil {
			ui.Text(c, "OpenBot is not installed here: the board has no OpenBot members.").FontSize(12).TextColor(p.muted).Wrap()
		} else {
			ui.Field(c, "OpenBot channel", func() {
				opts := []string{"None"}
				for _, ch := range o.Channels {
					if !ch.Archived {
						opts = append(opts, "#"+ch.Name)
					}
				}
				cur := "None"
				if ch := o.channel(bd.bdChannel); ch != nil {
					cur = "#" + ch.Name
				}
				if ui.Select(c.Key("bd-channel"), &cur, opts).Label("OpenBot channel").Tooltip("Show the channel's tasks on the board, read-only").Changed() {
					bd.bdChannel = ""
					for _, ch := range o.Channels {
						if "#"+ch.Name == cur {
							bd.bdChannel = ch.ID
							for _, m := range ch.Members { // its members, to start with
								bd.bdAgents[m] = true
							}
						}
					}
				}
			})
			ui.Field(c, "Members: OpenBot agents", func() {
				ui.Column(c).Gap(2).MaxHeight(220).Children(func() {
					ui.Scroll(c).Gap(2).Children(func() {
						for _, a := range o.Agents {
							on := bd.bdAgents[a.ID]
							row := ui.ButtonBase(c.Key("bd-agent-"+a.ID)).Label(a.Name).FillWidth().Padding(5, 6).Radius(controlRadius).Gap(10).AlignItems(ui.Center)
							if row.Hovered() {
								row.Background(p.ink.Alpha(0.05))
							}
							if row.Clicked() {
								bd.bdAgents[a.ID] = !on
							}
							row.Children(func() {
								ui.Checkbox(c, &on, "").Label(a.Name)
								avatar(c, p, a, 26)
								ui.Column(c).Grow(1).MinWidth(0).Children(func() {
									ui.Text(c, a.Name).FontSize(13).FontWeight(500).MaxLines(1)
									ui.Text(c, a.Provider+" · "+a.Model).FontSize(11).Font("monospace").TextColor(p.muted).MaxLines(1)
								})
								if ch := o.channel(bd.bdChannel); ch != nil && ch.Lead == a.ID {
									pill(c, "Lead", p.brand)
								}
							})
						}
					})
				})
			})
		}
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if button(c, p, "bd-cancel", "Cancel", nil, ghost).Clicked() {
				bd.boardDialog = false
			}
			label := "Create"
			if bd.boardEdit != nil {
				label = "Save"
			}
			if buttonIf(c, p, "bd-save", label, nil, primary, strings.TrimSpace(bd.bdName) == "").Clicked() {
				bd.saveBoardDialog()
			}
		})
	})
}

func (bd *board) saveBoardDialog() {
	var agents []string
	if bd.openbot != nil {
		for _, a := range bd.openbot.Agents { // in OpenBot's order
			if bd.bdAgents[a.ID] {
				agents = append(agents, a.ID)
			}
		}
	}
	dir := expandHome(strings.TrimSpace(bd.bdDir))
	if pr := bd.boardEdit; pr != nil {
		pr.Name, pr.Color, pr.Dir, pr.Channel, pr.Agents = strings.TrimSpace(bd.bdName), bd.bdColor, dir, bd.bdChannel, agents
	} else {
		pr := bd.newProject(bd.bdName, bd.bdColor, dir, agents, bd.bdChannel)
		bd.Current = pr.ID
	}
	bd.boardDialog = false
	bd.save()
}

// sessionAgentName is the OpenBot agent a session runs as, for its card.
func (bd *board) sessionAgentName(s *Session) string {
	if a := bd.openbot.agentOfDir(s.Dir); a != nil {
		return a.Name
	}
	return filepath.Base(s.Dir)
}

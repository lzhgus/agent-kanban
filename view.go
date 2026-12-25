package main

// The board's look: sage-tinted paper over a
// translucent sidebar, floating rounded panes that part by background steps
// and soft shadows rather than outlines, one lime accent, and monospace for
// what machines say. Running work breathes: its status dot pulses.

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// palette holds the board's colors, light and dark.
type palette struct {
	window, pane, column, card, pill, stroke ui.Color
	ink, muted, brand, lime, amber, red, sky ui.Color
}

var (
	lightPalette = palette{
		window: ui.Hex("#f4f5f1"), pane: ui.Hex("#ffffff"), column: ui.Hex("#f4f5f1"), card: ui.Hex("#ffffff"),
		pill: ui.Hex("#eef0ea"), stroke: ui.Hex("#e4e6df"),
		ink: ui.Hex("#13160f"), muted: ui.Hex("#75707d"), brand: ui.Hex("#4f7d14"), lime: ui.Hex("#c3ec74"),
		amber: ui.Hex("#b07812"), red: ui.Hex("#d64545"), sky: ui.Hex("#2b7bbf"),
	}
	darkPalette = palette{
		window: ui.Hex("#111310"), pane: ui.Hex("#141713"), column: ui.Hex("#191c17"), card: ui.Hex("#20241e"),
		pill: ui.Hex("#262b23"), stroke: ui.Hex("#2a2f27"),
		ink: ui.Hex("#f4f6f0"), muted: ui.Hex("#9a95a2"), brand: ui.Hex("#c3ec74"), lime: ui.Hex("#c3ec74"),
		amber: ui.Hex("#f5b84a"), red: ui.Hex("#ff6b6b"), sky: ui.Hex("#7cc7ff"),
	}
)

// theme gives the widgets (inputs, selects, scroll bars) the palette.
func (p palette) theme(base *ui.Theme) *ui.Theme {
	t := *base
	t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = p.pane, p.pill, p.pill.Mix(p.ink, 0.06), p.pill.Mix(p.ink, 0.1)
	t.Border, t.Text, t.TextMuted = p.stroke, p.ink, p.muted
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = p.lime, p.lime.Mix(p.ink, 0.06), p.lime.Mix(p.ink, 0.12), ui.Hex("#13160f")
	t.Danger, t.Warning, t.Success = p.red, p.amber, p.brand
	t.Selection, t.Focus = p.lime.Alpha(0.45), p.brand
	t.Radius = 8
	return &t
}

func (p palette) agent(name string) ui.Color {
	dark := p.ink == darkPalette.ink
	switch name {
	case "claude":
		return pick(dark, "#e8956b", "#c96442")
	case "codex":
		return p.sky
	case "antigravity":
		return pick(dark, "#c3ec74", "#5f8f1f")
	case "copilot":
		return pick(dark, "#b9a3e3", "#7d5fc9")
	case "grok":
		return pick(dark, "#d6d3cd", "#3d3a36")
	case "pi":
		return pick(dark, "#f0c36b", "#b07d12")
	case "opencode":
		return pick(dark, "#9fb4c8", "#4a6378")
	case "kimi":
		return pick(dark, "#7fb2ff", "#2563c9")
	}
	return p.muted
}

func pick(dark bool, d, l string) ui.Color {
	if dark {
		return ui.Hex(d)
	}
	return ui.Hex(l)
}

func (p palette) status(s Status) ui.Color {
	switch s {
	case Running:
		return p.brand
	case Review, Confirm:
		return p.amber
	case Done:
		return p.muted
	case Failed:
		return p.red
	}
	return p.sky
}

var statusHint = map[Status]string{Todo: "not started", Running: "working", Review: "needs you", Done: "finished", Failed: "stopped on an error"}

// Icons from Lucide (ISC), drawn in the text's color.
func lucide(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

var (
	iconCollapse = lucide(`<path d="m14 6-6 6 6 6"/>`)
	iconPlus     = lucide(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	iconX        = lucide(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	iconPlay     = lucide(`<polygon points="6 3 20 12 6 21 6 3"/>`)
	iconStop     = lucide(`<rect width="14" height="14" x="5" y="5" rx="2"/>`)
	iconTrash    = lucide(`<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
	iconArrow    = lucide(`<path d="M5 12h14"/><path d="m12 5 7 7-7 7"/>`)
	iconEye      = lucide(`<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>`)
	iconFolder   = lucide(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	iconKanban   = lucide(`<path d="M6 5v11"/><path d="M12 5v6"/><path d="M18 5v14"/>`)
	iconMerge    = lucide(`<circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M6 21V9a9 9 0 0 0 9 9"/>`)
	iconRepeat   = lucide(`<path d="m17 2 4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="m7 22-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/>`)
	iconPR       = lucide(`<circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M13 6h3a2 2 0 0 1 2 2v7"/><line x1="6" x2="6" y1="9" y2="21"/>`)
	iconCode     = lucide(`<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>`)
	iconTerminal = lucide(`<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>`)
	iconBranch   = lucide(`<line x1="6" x2="6" y1="3" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`)
)

const (
	titleBarHeight = 52
	sidebarWidth   = 236
	detailWidth    = 400
	changesWidth   = 680 // the detail pane while it shows a diff
	paneRadius     = 12
	controlRadius  = 8 // every button and field: one radius
	pulse          = 900 * time.Millisecond
)

// ── frame ───────────────────────────────────────────────────────────────────

func (b *board) view(c *ui.Context) {
	b.inView = true
	defer func() { b.inView = false }()
	p := lightPalette
	if c.Theme().Dark {
		p = darkPalette
	}
	c.SetTheme(p.theme(c.Theme()))
	b.look()
	c.OnShortcut(ui.Cmd, ui.KeyJ, b.jumpNext)
	c.OnShortcut(ui.Cmd, ui.KeyN, func() { b.composing = true })
	if !b.composing && c.Shortcut(0, ui.KeyEscape) {
		if b.quickAdding {
			b.quickAdding, b.searchFocus = false, false
		} else if b.selected != nil || b.selectedSession != "" {
			b.selected, b.selectedSession = nil, ""
		} else {
			b.clearFilters()
		}
	}
	vibrant := c.Vibrancy()
	if vibrant {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(p.window)
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		b.sidebarView(c, p)
		ui.Row(c).Grow(1).MinWidth(0).Gap(8).Padding(8, 8, 8, 0).AlignItems(ui.Stretch).Children(func() {
			b.boardPane(c, p)
			if b.selected != nil {
				b.detailView(c, p, b.selected)
			} else if s := b.findSession(b.selectedSession); s != nil {
				b.sessionDetailView(c, p, s)
			}
		})
	})
}

// pane is a floating panel: background steps and a soft shadow, no outline.
func pane(e ui.Element, p palette) ui.Element {
	return e.Radius(paneRadius).Background(p.pane).
		Shadow(0, 1, 2, 0, p.ink.Alpha(0.05)).Shadow(0, 8, 24, -8, p.ink.Alpha(0.08))
}

// ── sidebar ─────────────────────────────────────────────────────────────────

func (b *board) sidebarView(c *ui.Context, p palette) {
	ui.Column(c).Width(sidebarWidth).Shrink(0).Padding(0, 12, 14, 12).Gap(4).Children(func() {
		ui.Box(c).Height(titleBarHeight - 8).DragWindow() // under the traffic lights
		ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 4, 10, 4).Children(func() {
			ui.Box(c).Size(24, 24).Radius(7).Background(p.lime).Center().Children(func() {
				ui.Icon(c, iconKanban).Size(14, 14).TextColor(ui.Hex("#13160f"))
			})
			ui.Text(c, "Agent Kanban").FontSize(14).Bold()
		})
		if button(c, p, "new-task", "New task", iconPlus, primary).FillWidth().Clicked() {
			b.composing = !b.composing
		}
		b.waitingRow(c, p)
		ui.Text(c, "AGENTS").FontSize(10.5).Bold().LetterSpacing(0.8).TextColor(p.muted).Padding(18, 6, 6, 6)
		b.agentRow(c, p, "", "All agents")
		for _, name := range []string{"claude", "codex", "antigravity", "copilot", "grok", "pi", "opencode", "kimi"} {
			b.agentRow(c, p, name, name)
		}
		b.schedulesView(c, p)
		ui.Box(c).Grow(1)
		b.terminalRow(c, p)
		b.limitRow(c, p)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(6).Children(func() {
			statusDot(c, p.brand, false)
			ui.Text(c, "Watching Claude Code, Codex, Antigravity & Grok").FontSize(11).TextColor(p.muted).Wrap().Shrink(1).MinWidth(0)
		})
		ui.Text(c, "Outside sessions idle 2 h move to Done.").FontSize(11).TextColor(p.muted).Wrap().Padding(0, 6)
	})
}

// schedulesView lists the schedules: when each runs next, to run it now
// or delete it.
func (b *board) schedulesView(c *ui.Context, p palette) {
	if len(b.Schedules) == 0 {
		return
	}
	ui.Text(c, "SCHEDULES").FontSize(10.5).Bold().LetterSpacing(0.8).TextColor(p.muted).Padding(18, 6, 6, 6)
	for _, s := range b.Schedules {
		row := ui.Row(c.Key(fmt.Sprint("schedule-", s.ID))).FillWidth().Padding(6, 6, 6, 8).Radius(controlRadius).Gap(6).AlignItems(ui.Center).Label(s.Title).Tooltip(s.Prompt)
		hover := row.Hovered()
		if hover {
			row.Background(p.ink.Alpha(0.05))
		}
		row.Children(func() {
			ui.Icon(c, iconRepeat).Size(13, 13).TextColor(p.muted).Shrink(0)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, s.Title).FontSize(12.5).FontWeight(500).MaxLines(1)
				ui.Text(c, s.rule()).FontSize(11).TextColor(p.muted).MaxLines(1)
				ui.Text(c, "Next "+s.Next.Format("Mon Jan 2, 15:04")).FontSize(11).TextColor(p.muted).MaxLines(1)
			})
			if hover {
				if button(c, p, "run-now", "", iconPlay, ghost).Label("Run now").Tooltip("Run now").Clicked() {
					b.fire(s)
					b.save()
				}
				if button(c, p, "unschedule", "", iconTrash, ghost).Label("Delete schedule").Tooltip("Delete the schedule; its tasks stay").Clicked() {
					b.unschedule(s)
				}
			}
		})
	}
}

// waitingRow counts the tasks waiting for you; a click, or Cmd+J, opens the
// next.
func (b *board) waitingRow(c *ui.Context, p palette) {
	n := len(b.unread())
	if n == 0 {
		return
	}
	row := ui.ButtonBase(c.Key("waiting")).Label("Next waiting for you").FillWidth().Padding(7, 8).Radius(controlRadius).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if row.Hovered() {
		row.Background(p.ink.Alpha(0.05))
	}
	if row.Clicked() {
		b.jumpNext()
	}
	row.Children(func() {
		ui.Box(c).Size(8, 8).Radius(4).Background(p.amber).Margin(0, 2)
		ui.Text(c, fmt.Sprintf("%d waiting for you", n)).FontSize(13).FontWeight(500).Grow(1)
		ui.Text(c, "⌘J").FontSize(11).Font("monospace").TextColor(p.muted)
	})
}

// terminalCommand adds the board's MCP server to Claude Code, for every
// folder you run it in.
func terminalCommand(url string) string {
	return "claude mcp add --transport http --scope user " + outsideName + " " + url
}

// terminalRow copies the command that lets Claude Code in your terminal file
// tasks on the board, wait for them and message them.
func (b *board) terminalRow(c *ui.Context, p palette) {
	if b.outsideURL == "" {
		return
	}
	label := "Copy the command"
	if c.Now().Sub(b.copied) < 3*time.Second {
		label = "Copied: paste it in a terminal"
	}
	row := ui.ButtonBase(c.Key("terminal")).Label("Use the board from your terminal").FillWidth().Padding(7, 8).Radius(controlRadius).Column().Gap(2).AlignItems(ui.Stretch).Cursor(ui.CursorPointer).
		Tooltip("Adds the board to Claude Code as an MCP server: in your terminal, it can file tasks here, wait for them and message them")
	if row.Hovered() {
		row.Background(p.ink.Alpha(0.05))
	}
	if row.Clicked() && b.copyText != nil {
		b.copyText(terminalCommand(b.outsideURL))
		b.copied = c.Now()
	}
	row.Children(func() {
		ui.Text(c, "Use from your terminal").FontSize(12.5).FontWeight(500)
		ui.Text(c, label).FontSize(11).TextColor(p.muted)
	})
}

// limitRow sets how many agents run at once; more wait in the queue.
func (b *board) limitRow(c *ui.Context, p palette) {
	n := float64(b.maxRunning())
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(6).Children(func() {
		ui.Text(c, "Agents at once").FontSize(12).TextColor(p.muted).Grow(1)
		ui.Textf(c, "%.0f", n).FontSize(13).FontWeight(600).FontFeatures("tnum")
		if ui.Stepper(c.Key("max-running"), &n, 1, 10, 1).Label("Agents at once").Changed() {
			b.setMaxRunning(int(n))
		}
	})
}

// agentRow filters the board to one agent and shows what it spent: the
// board's runs, and the sessions watched in the last 24 hours.
func (b *board) agentRow(c *ui.Context, p palette, name, label string) {
	var u Usage
	n, total := 0, 0
	for _, t := range b.Tasks {
		if name == "" || t.Agent == name {
			n++
			u.add(t.Usage)
		}
		for agent, o := range t.Others { // reviews count for the reviewer
			if name == "" || agent == name {
				u.add(o)
			}
		}
	}
	total = u.Input + u.CacheRead + u.CacheWrite + u.Output
	for _, s := range b.sessions {
		if name == "" || s.Agent == name {
			n++
			total += s.Tokens
		}
	}
	row := ui.ButtonBase(c.Key("agent-"+label)).Label(label).FillWidth().Padding(7, 8).Radius(controlRadius).Column().Gap(2).AlignItems(ui.Stretch).Justify(ui.Start)
	switch {
	case b.filter == name:
		row.Background(p.pane.Alpha(0.75)).Shadow(0, 1, 2, 0, p.ink.Alpha(0.06))
	case row.Hovered():
		row.Background(p.ink.Alpha(0.05))
	}
	if row.Clicked() {
		b.filter = name
	}
	row.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if name == "" {
				ui.Icon(c, iconKanban).Size(12, 12).TextColor(p.muted)
			} else {
				ui.Box(c).Size(8, 8).Radius(4).Background(p.agent(name)).Margin(0, 2)
			}
			ui.Text(c, label).FontSize(13).FontWeight(500).Grow(1)
			ui.Text(c, fmt.Sprint(n)).FontSize(11).TextColor(p.muted).FontFeatures("tnum")
		})
		ui.Text(c, tokens(total)+" tokens"+cost(u.CostUSD)).FontSize(11).Font("monospace").TextColor(p.muted).Padding(0, 0, 0, 18)
		if q := b.quotas[name]; q != nil {
			quotaView(c, p, q)
		}
	})
}

// quotaView shows an agent's plan windows: how much is used, and when each
// resets.
func quotaView(c *ui.Context, p palette, q *Quota) {
	ui.Column(c).Gap(3).Padding(3, 0, 0, 18).Children(func() {
		if q.Err != "" {
			ui.Text(c, q.Err).FontSize(10.5).TextColor(p.muted).MaxLines(2).Wrap()
			return
		}
		for i, w := range q.Windows {
			if i == 3 {
				break
			}
			color := p.brand
			switch {
			case w.Used >= 85:
				color = p.red
			case w.Used >= 60:
				color = p.amber
			}
			tip := fmt.Sprintf("%s: %.0f%% used", w.Label, w.Used)
			if !w.ResetsAt.IsZero() {
				tip += ", resets " + w.ResetsAt.Local().Format("Mon 15:04")
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Tooltip(tip).Children(func() {
				ui.Text(c, w.Label).FontSize(10.5).TextColor(p.muted).Width(44).MaxLines(1)
				ui.Box(c).Width(64).Height(4).Radius(2).Background(p.ink.Alpha(0.08)).Children(func() {
					ui.Box(c).Width(64 * float32(w.Used) / 100).Height(4).Radius(2).Background(color)
				})
				ui.Text(c, fmt.Sprintf("%.0f%%", w.Used)).FontSize(10.5).Font("monospace").FontFeatures("tnum").Width(30)
				ui.Text(c, until(c.Now(), w.ResetsAt)).FontSize(10.5).TextColor(p.muted).MaxLines(1)
			})
		}
		if age := c.Now().Sub(q.At); age > time.Hour {
			ui.Text(c, "as of "+ago(c.Now(), q.At)+" ago").FontSize(10).TextColor(p.muted)
		}
	})
}

// ── board ───────────────────────────────────────────────────────────────────

func (b *board) boardPane(c *ui.Context, p palette) {
	b.trackLandings(c.Now())
	pane(ui.Column(c).Grow(1).MinWidth(0), p).Children(func() {
		for _, t := range b.Tasks {
			if t.Status == Running {
				c.After(time.Second)
				break
			}
		}
		var cols []column
		for _, s := range columns {
			col := b.items(s, c.Now())
			if s != Failed || len(col.items)+col.hidden > 0 {
				cols = append(cols, col)
			}
		}
		w, _ := c.Size()
		avail := w - sidebarWidth - 8
		if b.selected != nil || b.selectedSession != "" {
			avail -= b.detailWidth() + 8
		}
		if avail < 348 { // a wide diff can leave less than the compact header needs
			ui.ScrollHorizontal(c).Height(titleBarHeight).Shrink(0).Children(func() {
				b.boardHeader(c, p, cols, 348)
			})
		} else {
			b.boardHeader(c, p, cols, avail)
		}
		if b.composing {
			b.composerView(c, p)
		}
		// The columns share the pane's width, down to a minimum; past it,
		// as beside a diff, they scroll sideways.
		space := avail - 24 - float32(10*(len(cols)-1))
		open := len(cols)
		for _, col := range cols {
			if b.Collapsed[col.status] {
				space -= 40
				open--
			}
		}
		width := space / float32(max(1, open))
		todoWidth := max(224, width) // room for quick add and Auto
		if !b.Collapsed[Todo] && open > 1 {
			width = (space - todoWidth) / float32(open-1)
		}
		var cards [][]ui.Element
		ui.ScrollHorizontal(c.Key("columns")).Grow(1).MinHeight(0).Gap(10).Padding(4, 12, 12, 12).AlignItems(ui.Stretch).Children(func() {
			for _, col := range cols {
				w := max(150, width)
				if col.status == Todo {
					w = todoWidth
				}
				if b.Collapsed[col.status] {
					w = 40
				}
				if rows := b.columnView(c, p, col, w); len(rows) > 0 {
					cards = append(cards, rows)
				}
			}
		})
		navigate(c, cards)
	})
}

// navigate uses just this frame's cards, in the order they appear.
// Leave arrows to the focused control everywhere else.
func navigate(c *ui.Context, cols [][]ui.Element) {
	if len(cols) == 0 {
		return
	}
	if !c.Root().FocusWithin() {
		if c.Shortcut(0, ui.KeyJ) || c.Shortcut(0, ui.KeyDown) {
			cols[0][0].Focus().ScrollIntoView()
		}
		return
	}
	for x, col := range cols {
		for y, e := range col {
			if !e.Focused() {
				continue
			}
			switch {
			case e.Shortcut(0, ui.KeyJ), e.Shortcut(0, ui.KeyDown):
				y++
			case e.Shortcut(0, ui.KeyK), e.Shortcut(0, ui.KeyUp):
				y--
			case e.Shortcut(0, ui.KeyH), e.Shortcut(0, ui.KeyLeft):
				x--
			case e.Shortcut(0, ui.KeyL), e.Shortcut(0, ui.KeyRight):
				x++
			default:
				return
			}
			if x >= 0 && x < len(cols) && y >= 0 {
				cols[x][min(y, len(cols[x])-1)].Focus().ScrollIntoView()
			}
			return
		}
	}
}

func (b *board) boardHeader(c *ui.Context, p palette, cols []column, width float32) {
	title := "All agents"
	if b.filter != "" {
		title = b.filter
	}
	ui.Row(c).Width(width).Height(titleBarHeight).Shrink(0).Padding(0, 10).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Text(c, title).Label("Board title").FontSize(15).Bold().Shrink(0)
		if width >= 740 {
			ui.Text(c, boardSummary(cols)).FontSize(12).TextColor(p.muted).MaxLines(1)
		}
		ui.Box(c).Grow(1)
		search := ui.TextInput(c.Key("search"), &b.search).FocusBind(&b.searchFocus, true).Label("Search").Placeholder("Search").Tooltip("Search (⌘F or /)").
			Height(30).Width(210).Shrink(1).MinWidth(0).FontSize(12.5)
		// Text inputs take printable keys before window shortcuts. The diff
		// handles its own text, so leave its keys to it explicitly.
		if c.Shortcut(ui.Cmd, ui.KeyF) || !b.diffFocus.FocusWithin(c) && c.Shortcut(0, ui.KeySlash) {
			search.Focus().ScrollIntoView()
		}
		if !b.composing && !b.quickAdding && search.Shortcut(0, ui.KeyEscape) {
			b.search, b.searchFocus = "", false
		}
		b.projectMenu(c, p, width)
		if b.filtered() && button(c, p, "clear", "Clear", nil, ghost).Padding(0, 5).Shrink(0).Clicked() {
			b.clearFilters()
		}
	})
}

func (b *board) projectMenu(c *ui.Context, p palette, width float32) {
	choices := b.projects()
	name := "All projects"
	if b.project != "" {
		name = filepath.Base(b.project)
		for _, choice := range choices {
			if choice.dir == b.project {
				name = choice.name
				break
			}
		}
	}
	button(c, p, "project", name, iconFolder, secondary).Label("Project").Tooltip(b.project).
		Padding(0, 7).MaxWidth(min(160, width*0.30)).Shrink(0).PopoverMenuButton(func(m *ui.Menu) {
		if m.Item("All projects").Radio(b.project == "").Chosen() {
			b.project = ""
		}
		for _, choice := range choices {
			if m.Item(choice.label()).Radio(b.project == choice.dir).Chosen() {
				b.project = choice.dir
			}
		}
	})
}

func (b *board) composerView(c *ui.Context, p palette) {
	ui.Column(c.Key("composer")).Margin(0, 12, 8, 12).Padding(12).Gap(10).Radius(10).Background(p.column).Children(func() {
		ui.TextArea(c.Key("prompt"), &b.prompt).Placeholder("Describe the task. The agent works in the folder below.").Label("Prompt").Height(72).Radius(controlRadius).Background(p.pane)
		// Rows wrap: the composer is narrow while a task is open.
		ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Select(c.Key("agent"), &b.agent, agentChoices).Label("Agent").Width(130)
			ui.TextInput(c.Key("model"), &b.model).Placeholder("Model (default)").Label("Model").Width(140)
			ui.Row(c).Grow(1).MinWidth(220).Gap(6).AlignItems(ui.Center).Children(func() {
				if button(c, p, "choose-dir", "", iconFolder, ghost).Label("Choose folder").Tooltip("Choose folder").Clicked() {
					b.chooseFolder(b.dir, func(dir string) { b.dir = dir })
				}
				ui.TextInput(c.Key("dir"), &b.dir).Placeholder("Working directory").Label("Working directory").Grow(1).Font("monospace").FontSize(12)
			})
			ui.TextInput(c.Key("title"), &b.title).Placeholder("Title (optional)").Label("Title").Width(160)
		})
		ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Select(c.Key("repeat"), &b.repeat, repeatChoices).Label("Repeat").Width(130).Tooltip("Run it on a timetable: each run is a new task")
			if b.repeat != once {
				ui.TextInput(c.Key("at"), &b.at).Placeholder("09:00").Label("At").Width(70).Font("monospace").FontSize(12).Tooltip("The time it runs, 24-hour; every hour runs at its minute")
			}
			ui.Checkbox(c.Key("plan-first"), &b.PlanFirst, "Plan first").Tooltip("The agent writes a plan, without changing files, and waits for you to confirm it")
			ui.Checkbox(c.Key("lead"), &b.lead, "Lead").Tooltip("The agent leads: it splits the work into subtasks for other agents, waits for them and merges their branches")
			ui.Box(c).Grow(1)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if button(c, p, "cancel", "Cancel", nil, ghost).Clicked() || c.Shortcut(0, ui.KeyEscape) {
					b.composing, b.searchFocus = false, false
				}
				empty := strings.TrimSpace(b.prompt) == ""
				if b.repeat != once {
					_, _, ok := parseAt(b.at)
					if buttonIf(c, p, "schedule", "Schedule", iconRepeat, primary, empty || !ok).Clicked() {
						b.schedule(c.Now())
						b.composing = false
					}
					return
				}
				if buttonIf(c, p, "add", "Add", nil, secondary, empty).Clicked() {
					b.add(false)
					b.composing = false
				}
				if buttonIf(c, p, "add-run", "Add & Run", iconPlay, primary, empty).Clicked() {
					b.add(true)
					b.composing = false
				}
			})
		})
		ui.Text(c, "Runs headless with permissions bypassed: pick a folder you trust it with.").FontSize(11).TextColor(p.muted).Wrap()
	})
}

func (b *board) columnView(c *ui.Context, p palette, list column, width float32) (cards []ui.Element) {
	s := list.status
	col := ui.Column(c.Key(s)).Width(width).Shrink(0).Padding(10, 8, 8, 8).Gap(8).Radius(10).Background(p.column)
	// A column takes tasks and sessions both: one Drop of any, as an
	// element takes the type of its last Drop or DragOver only.
	over := false
	switch v, _ := ui.DragOver[any](col); v := v.(type) {
	case *Task:
		over = v.Status != s
	case *Session:
		over = (s == Done || s == Review) && b.sessionStatusAt(v, c.Now()) != s
	}
	if over {
		col.Background(p.lime.Alpha(0.16)).Border(1, p.brand.Alpha(0.5)).BorderStyle(ui.BorderDashed)
	}
	// The drop itself showed where the card went, unless starting it failed.
	switch v, _ := ui.Drop[any](col); v := v.(type) {
	case *Task:
		b.move(v, s)
		if l := taskLanding(v); l.column == s && b.landings[v].column != s {
			b.landings[v] = l
		}
	case *Session:
		b.moveSession(v, s)
		if key := v.key(); b.sessionStatusAt(v, c.Now()) == s && b.landings[key].column != s {
			b.landings[key] = landing{column: s}
		}
	}
	if b.Collapsed[s] {
		col.Padding(10, 0).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label("Expand " + string(s)).Tooltip("Expand " + string(s))
		if col.Clicked() {
			b.setCollapsed(s, false)
		}
		col.Children(func() {
			statusDot(c, p.status(s), false)
			ui.Textf(c, "%d", len(list.items)).FontSize(12).Bold()
			if s == Todo {
				b.quickButton(c, p)
				b.autoSwitch(c)
			}
		})
		return nil
	}
	if s == Todo && col.DoubleClicked() { // a double click on the column, not on a card, adds a task
		b.quickAdding = true
	}
	col.Children(func() {
		head := ui.Row(c).Height(32).Shrink(0).Gap(5).AlignItems(ui.Center).Padding(0, 2, 2, 0).Tooltip(statusHint[s])
		head.Children(func() {
			if head.Hovered() {
				if button(c, p, "collapse", "", iconCollapse, secondary).Size(18, 22).Label("Collapse " + string(s)).Clicked() {
					b.setCollapsed(s, true)
				}
			} else {
				ui.Box(c).Width(18).Center().Children(func() { statusDot(c, p.status(s), false) })
			}
			ui.Text(c, string(s)).FontSize(12.5).Bold().MaxLines(1).Shrink(0)
			ui.Text(c, fmt.Sprint(len(list.items))).FontSize(11.5).TextColor(p.muted).FontFeatures("tnum").Shrink(0)
			if s == Todo {
				b.todoControls(c, p)
			} else if s == Done {
				ui.Box(c).Grow(1)
				button(c, p, "window", b.DoneWindow+" ▾", nil, ghost).Label("Done window").Padding(0, 4).PopoverMenuButton(func(m *ui.Menu) {
					for _, window := range []string{"24h", "7d", "All"} {
						if m.Item(window).Radio(b.DoneWindow == window).Chosen() {
							b.setDoneWindow(window)
						}
					}
				})
			}
		})
		ui.Scroll(c).Grow(1).Gap(8).Padding(2).Children(func() {
			if s == Todo && b.quickAdding {
				b.quickAddView(c, p)
			}
			n := min(len(list.items), pageSize+b.more[s])
			for _, i := range list.items[:n] {
				cards = append(cards, b.cardView(c, p, i, s, width))
			}
			if n < len(list.items) && button(c, p, "more", "Show more", nil, ghost).Clicked() {
				b.more[s] += pageSize
			}
			if list.older > 0 && button(c, p, "older", fmt.Sprintf("Show %d older", list.older), nil, ghost).Clicked() {
				b.setDoneWindow("All")
			}
			if list.hidden > 0 {
				ui.Textf(c, "%d hidden by filters", list.hidden).FontSize(11.5).TextColor(p.muted).Wrap().Padding(4)
			}
			if n+list.hidden+list.older == 0 && !(s == Todo && b.quickAdding) {
				empty := "Nothing here"
				if s == Todo {
					empty = "Double-click to add a task"
				}
				ui.Text(c, empty).FontSize(11.5).TextColor(p.muted.Alpha(0.7)).Padding(14, 6)
			}
		})
	})
	return cards
}

// todoControls sit in the To Do column's header: a quick add, and Auto,
// which has free agents pick its tasks up.
func (b *board) todoControls(c *ui.Context, p palette) {
	ui.Box(c).Grow(1)
	b.quickButton(c, p)
	ui.Text(c, "Auto").FontSize(11).TextColor(p.muted)
	b.autoSwitch(c)
}

func (b *board) quickButton(c *ui.Context, p palette) {
	if button(c, p, "quick-add", "", iconPlus, ghost).Label("Add a task").Tooltip("Add a task (or double-click the column)").Clicked() {
		if b.Collapsed[Todo] {
			b.setCollapsed(Todo, false)
		}
		b.quickAdding = true
	}
}

func (b *board) autoSwitch(c *ui.Context) {
	on := b.AutoPickup
	if ui.Switch(c.Key("auto"), &on).Label("Auto pickup").Tooltip("Auto: free agents pick tasks up, first come first; one each. Tasks agents file plan first.").Changed() {
		b.setAutoPickup(on)
	}
}

// quickAddView files a task from the column: Enter adds it, Escape closes.
func (b *board) quickAddView(c *ui.Context, p palette) {
	if b.quickAgent == "" {
		b.quickAgent = anyAgent
	}
	ui.Column(c.Key("quick-add")).Gap(8).Padding(10).Radius(10).Background(p.card).InsetShadow(0, 0, 0, 1, p.brand.Alpha(0.6)).Children(func() {
		ui.TextArea(c.Key("quick-text"), &b.quick).Lines(2, 6).AutoFocus().Placeholder("What should an agent do?").Label("New task").
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods == 0 {
					b.quickAdd(k.Text(), b.quickAgent)
					k.SetText("")
					b.quickAdding = false
					return true
				}
				return false
			})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Select(c.Key("quick-agent"), &b.quickAgent, agentChoices).Label("Agent").Width(120).Shrink(1).MinWidth(70)
			ui.Box(c).Grow(1)
			if buttonIf(c, p, "quick-add-go", "Add", nil, primary, strings.TrimSpace(b.quick) == "").Clicked() {
				b.quickAdd(b.quick, b.quickAgent)
				b.quick, b.quickAdding = "", false
			}
		})
		// The folder it works in: the last one chosen, a click to choose another.
		ui.Row(c).Children(func() {
			if button(c, p, "quick-dir", filepath.Base(expandHome(b.dir)), iconFolder, ghost).Label("Folder").Tooltip(b.dir + ": click to choose another folder").Shrink(1).MinWidth(0).Clicked() {
				b.chooseFolder(b.dir, func(dir string) { b.dir = dir })
			}
		})
	})
}

// card is the shared face of a task and a session.
func card(e ui.Element, p palette, selected bool, cue ui.Color) {
	e.Focusable().FocusRing(false).Cursor(ui.CursorPointer).Padding(11, 12, 6, 12).Gap(6).Radius(10).Background(p.card).
		Shadow(0, 1, 2, 0, p.ink.Alpha(0.06)).InsetShadow(0, 0, 0, 1, p.stroke.Alpha(0.7))
	pose := ui.Pose{}
	switch {
	case e.Pressed():
		pose = ui.Pose{Scale: 0.98}
	case e.Hovered():
		e.Shadow(0, 6, 16, -4, p.ink.Alpha(0.14))
	}
	e.AnimatePose(pose, ui.Snappy)
	if cue.A != 0 {
		width := float32(3)
		if selected || e.Focused() {
			width = 4
		}
		e.InsetShadow(0, 0, 0, width, cue)
	}
	if selected || e.Focused() {
		e.InsetShadow(0, 0, 0, 2, p.brand)
	}
	if e.Focused() {
		e.Shadow(0, 0, 0, 2, p.brand.Alpha(0.22))
	}
	if e.Dragging() {
		e.Opacity(0.35)
	}
}

func agentLabel(c *ui.Context, p palette, name string, running bool) {
	ui.Row(c).Gap(6).Shrink(1).MinWidth(14).AlignItems(ui.Center).Children(func() {
		if running {
			statusDot(c, p.brand, true)
		} else {
			ui.Box(c).Size(7, 7).Radius(3.5).Background(p.agent(name))
		}
		ui.Text(c, name).FontSize(11.5).FontWeight(500).TextColor(p.agent(name)).MaxLines(1).Shrink(1).MinWidth(0)
	})
}

func cardTime(now time.Time, i boardItem) string {
	if i.at.IsZero() {
		return ""
	}
	if t := i.task; t != nil {
		if t.Status == Running {
			d := max(0, int(now.Sub(i.at)/time.Second))
			if d >= 3600 {
				return fmt.Sprintf("%dh %02dm", d/3600, d/60%60)
			}
			return fmt.Sprintf("%dm %02ds", d/60, d%60)
		}
		if t.Status == Confirm || pendingQuestion(t) {
			return "waiting " + ago(now, i.at)
		}
	}
	return ago(now, i.at)
}

func cardBadge(task *Task, p palette) (string, ui.Color) {
	if task == nil {
		return "", p.muted
	}
	switch {
	case pendingQuestion(task):
		return "Question", p.amber
	case task.Status == Queued:
		return "Queued", p.muted
	case task.picked && started(task):
		return "Auto", p.sky
	case task.rev != nil:
		return "AI review", p.sky
	case task.Status == Confirm:
		return "Plan", p.amber
	case task.Lead:
		return "Lead", p.brand
	case task.Sub:
		return fmt.Sprintf("Sub of #%d", task.From), p.muted
	case task.ReadOnly:
		return "Read-only", p.muted
	case task.Schedule != 0:
		return "Scheduled", p.muted
	}
	return "", p.muted
}

func (b *board) cardView(c *ui.Context, p palette, i boardItem, column Status, width float32) ui.Element {
	task := i.task
	var key any = task
	if task == nil {
		key = i.session.key()
	}
	e := ui.Column(c.Key(key))
	var title, agent, dir, note, usage string
	var working, selected bool
	color, lines := p.muted, 2
	if task != nil {
		title, agent, dir = task.Title, task.Agent, task.Dir
		working, selected = task.Status == Running, b.selected == task
		if !started(task) {
			e.Drag(task)
		}
		switch {
		case working && task.Note != "":
			note, color = "◆ "+task.Note, p.brand
		case pendingQuestion(task):
			note, color = task.Question.Text, p.amber
		case task.Status == Review && task.Err == "":
			note, lines = firstLine(task.Result), 1
		}
		if u := task.spent(); u.total() > 0 {
			usage = " · " + tokens(u.total()) + " tok" + cost(u.CostUSD)
		}
	} else {
		s := i.session
		title, agent, dir = s.Title, s.Agent, s.Dir
		working, selected = s.Working, b.selectedSession == s.key()
		if !working {
			e.Drag(s)
		}
		if column == Failed {
			note, color = s.Failed, p.red
		}
		if s.Tokens > 0 {
			usage = " · " + tokens(s.Tokens) + " tok"
		}
	}
	card(e.Label(title), p, selected, b.landings[key].color(c, p))
	bg := p.card
	if column == Failed {
		bg = bg.Mix(p.red, 0.06)
		e.Background(bg)
	}
	if e.Clicked() {
		b.openItem(i)
	}
	e.ContextMenu(func(m *ui.Menu) { b.cardMenu(m, i, column) })
	e.Children(func() {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			badge, color := cardBadge(task, p)
			if width < 184 && badge != "" {
				ui.Box(c).Size(8, 8).Tooltip(agent).Children(func() {
					dot := p.agent(agent)
					if working {
						dot = p.brand
					}
					statusDot(c, dot, working)
				})
			} else {
				agentLabel(c, p, agent, working)
			}
			ui.Box(c).Grow(1)
			if task == nil {
				ui.Icon(c, iconEye).Size(12, 12).TextColor(p.muted).Tooltip("Started outside the board: watched read-only")
				return
			}
			if badge != "" {
				pill(c, badge, color).Padding(3, 5).Shrink(1).MinWidth(0).MaxLines(1)
			}
			if task.Unread {
				ui.Box(c).Size(7, 7).Radius(4).Background(p.amber).Tooltip("Waiting for you: ⌘J opens the next")
			}
			ui.Text(c, fmt.Sprintf("#%d", task.ID)).FontSize(11).Font("monospace").TextColor(p.muted)
		})
		ui.Text(c, title).FontSize(13).FontWeight(600).Wrap().MaxLines(2)
		if task != nil && !working && task.Err != "" {
			ui.Text(c, task.Err).FontSize(11.5).TextColor(p.red).Wrap().MaxLines(2).Tooltip(task.Err)
		}
		if note != "" {
			ui.Text(c, note).FontSize(11.5).TextColor(color).Wrap().MaxLines(lines)
		}
		meta := filepath.Base(dir) + usage
		if age := cardTime(c.Now(), i); age != "" {
			meta = age + " · " + meta
		}
		ui.Row(c).Height(24).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, meta).FontSize(11).Font("monospace").TextColor(p.muted).MaxLines(1).Shrink(1).MinWidth(0)
			if task != nil && task.Changes.Files > 0 {
				diffStat(c, p, task.Changes.Added, task.Changes.Deleted)
			}
			if e.Hovered() || e.FocusWithin() {
				cardButtons(c, p, bg, b.actions(i, column), width)
			}
		})
	})
	return e
}

func cardButtons(c *ui.Context, p palette, bg ui.Color, actions []cardAction, width float32) {
	if len(actions) == 0 {
		return
	}
	row := ui.Row(c).Absolute().Right(0).Top(0).Height(24).Gap(4).Padding(0, 0, 0, 3).Background(bg)
	if width < 190 {
		row.Left(0).Justify(ui.End)
	}
	row.Children(func() {
		for _, a := range actions {
			label, kind := a.label, primary
			if label == "Stop" || label == "Cancel" || label == "Dismiss" {
				kind = secondary
			}
			var icon *ui.SVG
			if label == "Continue on the board" && width < 300 {
				label = "Continue"
				if len(actions) > 1 && width < 212 {
					label, icon = "", iconArrow
				}
			}
			btn := button(c, p, a.label, label, icon, kind).Height(24).Padding(0, 6).Label(a.label).Tooltip(a.label)
			// Keep the press here: otherwise moving it starts a drag of the card.
			btn.PointerPosition()
			if btn.Clicked() {
				a.run()
			}
		}
	})
}

// ── detail ──────────────────────────────────────────────────────────────────

func detailPane(c *ui.Context, p palette, key string, width float32, body func()) {
	pane(ui.Column(c.Key(key)).Width(width).Shrink(0).Padding(0, 16, 16, 16).Gap(12), p).Children(body)
}

func detailHeader(c *ui.Context, p palette, agent, model string, s Status, label string, closeIt func()) {
	ui.Row(c).Height(titleBarHeight).Shrink(0).Gap(8).AlignItems(ui.Center).DragWindow().Children(func() {
		agentLabel(c, p, agent, s == Running)
		if model != "" {
			ui.Text(c, model).FontSize(11).Font("monospace").TextColor(p.muted)
		}
		ui.Box(c).Grow(1)
		pill(c, label, p.status(s))
		if button(c, p, "close", "", iconX, ghost).Label("Close").Clicked() {
			closeIt()
		}
	})
}

func pill(c *ui.Context, text string, color ui.Color) ui.Element {
	return ui.Text(c, text).FontSize(11).FontWeight(600).TextColor(color).Background(color.Alpha(0.14)).Padding(3, 9).Radius(999)
}

func stat(c *ui.Context, p palette, label, value string) {
	ui.Column(c).Grow(1).Gap(3).Padding(8, 10).Radius(controlRadius).Background(p.column).Children(func() {
		ui.Text(c, label).FontSize(10).Bold().LetterSpacing(0.6).TextColor(p.muted)
		ui.Text(c, value).FontSize(13).Font("monospace").FontFeatures("tnum")
	})
}

func pathLine(c *ui.Context, p palette, dir string) {
	ui.Row(c).Gap(6).Shrink(1).MinWidth(0).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, iconFolder).Size(12, 12).TextColor(p.muted)
		ui.Text(c, dir).FontSize(11.5).Font("monospace").TextColor(p.muted).Selectable().MaxLines(1).Shrink(1).MinWidth(0)
	})
}

// logView shows what the agent did: prompts in the accent, tool calls
// muted, errors red, its words in ink.
func logView(c *ui.Context, p palette, key string, lines []string) {
	ui.Text(c, "ACTIVITY").FontSize(10).Bold().LetterSpacing(0.6).TextColor(p.muted)
	ui.Scroll(c.Key(key)).Grow(1).Gap(6).Padding(12).Radius(10).Background(p.column).Children(func() {
		if len(lines) == 0 {
			ui.Text(c, "No activity yet").FontSize(12).TextColor(p.muted)
		}
		for i, line := range lines {
			color := p.ink
			switch {
			case strings.HasPrefix(line, "› "):
				color = p.brand
			case strings.HasPrefix(line, "▸ "), strings.HasPrefix(line, "── "):
				color = p.muted
			case strings.HasPrefix(line, "✗ "):
				color = p.red
			}
			ui.Text(c.Key(i), line).FontSize(12).Font("monospace").LineHeight(1.45).TextColor(color).Wrap().MaxLines(14).Selectable()
		}
	})
}

// replyView continues the conversation: Enter sends, Shift+Enter breaks the
// line. The agent picks up where it stopped, its session resumed.
func replyView(c *ui.Context, p palette, b *board, task *Task) {
	ui.Row(c).Gap(8).AlignItems(ui.End).Children(func() {
		reply := ui.TextArea(c.Key("reply"), &task.draft).Lines(1, 6).Grow(1).Radius(controlRadius).Background(p.column).
			Placeholder(replyHint(task)).Label("Reply").
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false // Shift+Enter breaks the line
				}
				b.reply(task, k.Text())
				k.SetText("")
				return true
			})
		if b.replyFocus == task {
			reply.Focus()
			b.replyFocus = nil
		}
		if buttonIf(c, p, "send", "Send", iconArrow, primary, strings.TrimSpace(task.draft) == "").Clicked() {
			b.reply(task, task.draft)
		}
	})
}

func (b *board) detailView(c *ui.Context, p palette, task *Task) {
	detailPane(c, p, fmt.Sprint("task-", task.ID), b.detailWidth(), func() {
		label := string(task.Status)
		switch {
		case pendingQuestion(task):
			label = "Question"
		case task.Status == Confirm:
			label = "Plan ready"
		case task.Status == Running && task.rev != nil && strings.HasPrefix(task.Doing, "review"):
			label = fmt.Sprintf("Reviewing · %d/%d", task.rev.round, task.rev.rounds)
		case task.Status == Running && task.Doing == "revision":
			label = "Revising"
		case task.Status == Running && task.Doing == "plan":
			label = "Planning"
		case task.Status == Queued:
			label = fmt.Sprintf("Queued · %d of %d", slices.Index(b.queue, task)+1, len(b.queue))
		}
		detailHeader(c, p, task.Agent, task.Model, task.Status, label, func() { b.selected = nil })
		ui.Text(c, task.Title).FontSize(17).Bold().Wrap()
		meta := fmt.Sprintf("#%d", task.ID)
		if task.From != 0 {
			meta += fmt.Sprintf(" · from #%d", task.From)
		}
		ui.Text(c, meta).FontSize(11.5).TextColor(p.muted)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			pathLine(c, p, task.Dir)
			if task.Runs == 0 && !started(task) {
				if button(c, p, "change-dir", "Change folder", nil, ghost).Tooltip("Choose the folder the agent works in").Clicked() {
					b.chooseFolder(task.Dir, func(dir string) { b.setDir(task, dir) })
				}
				return
			}
			ui.Box(c).Grow(1)
			for _, o := range []struct {
				key  string
				app  launcher
				icon *ui.SVG
			}{{"open-editor", editorApp(), iconCode}, {"open-terminal", terminalApp(), iconTerminal}} {
				if button(c, p, o.key, "", o.icon, ghost).Label("Open in " + o.app.Name).Tooltip("Open " + task.workDir() + " in " + o.app.Name).Clicked() {
					b.openFolder(task, o.app)
				}
			}
		})
		if ws := task.WS; ws != nil {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				branchLine(c, p, task)
				if !canPublish(task) {
					return
				}
				ui.Box(c).Grow(1)
				label, tip := "Open PR", "Push "+ws.Branch+" and open a pull request into "+ws.Base
				if task.PR != "" {
					label, tip = "Update PR", "Push "+ws.Branch+" to "+task.PR
				}
				if task.pushing {
					label = "Pushing…"
				}
				if buttonIf(c, p, "publish", label, iconPR, ghost, task.workspaceBusy()).Tooltip(tip).Clicked() {
					b.publish(task)
				}
			})
		}
		u := task.spent()
		ui.Row(c).Gap(6).Children(func() {
			stat(c, p, "IN", tokens(u.Input+u.CacheRead+u.CacheWrite))
			stat(c, p, "OUT", tokens(u.Output))
			stat(c, p, "TIME", task.Duration.Round(time.Second).String())
			if u.CostUSD > 0 {
				stat(c, p, "COST", fmt.Sprintf("$%.2f", u.CostUSD))
			} else {
				stat(c, p, "TURNS", fmt.Sprint(task.Runs))
			}
		})
		if task.Err != "" {
			ui.Text(c, task.Err).FontSize(12).TextColor(p.red).Wrap().Padding(8, 10).Radius(controlRadius).Background(p.red.Alpha(0.1))
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			switch task.Status {
			case Running:
				if button(c, p, "stop", "Stop", iconStop, secondary).Clicked() {
					b.stop(task)
				}
				return
			case Queued:
				if button(c, p, "unqueue", "Cancel", iconX, secondary).Tooltip("Take it off the queue").Clicked() {
					b.stop(task)
				}
				return
			}
			if task.Status == Confirm && len(task.Plans) > 0 {
				if button(c, p, "confirm", "Confirm plan", iconPlay, primary).Tooltip("Build it: the agent implements the plan in the same conversation").Clicked() {
					b.confirm(task)
				}
			}
			if task.Runs == 0 {
				if button(c, p, "run", "Run", iconPlay, primary).Clicked() {
					b.start(task)
				}
			} else if button(c, p, "start-over", "Start over", iconPlay, secondary).Tooltip("Run the task again in a new conversation, on a new branch").Clicked() {
				b.start(task)
			}
			if ws := task.WS; canMerge(task) {
				label := "Merge into " + ws.Base
				if task.merging {
					label = "Merging…"
				}
				if buttonIf(c, p, "merge", label, iconMerge, primary, task.workspaceBusy()).Tooltip("Merge " + ws.Branch + " into " + ws.Base + " in " + ws.Repo).Clicked() {
					b.merge(task)
				}
			}
			ui.Box(c).Grow(1)
			if b.canUndo(task) && button(c, p, "undo", "Undo turn", nil, ghost).Tooltip("Put the code back as it was before the last turn, and take that turn out of the agent's conversation").Clicked() {
				b.undo(task)
			}
			if button(c, p, "delete", "Delete", iconTrash, danger).Clicked() {
				b.remove(task)
			}
		})
		b.otherAgentRow(c, p, task)
		tabs, labels := detailTabs(task)
		current := b.currentTab(task)
		if len(tabs) > 1 {
			i := slices.Index(tabs, current)
			if ui.Segmented(c.Key("detail-tab"), &i, labels...).Label("Detail view").Changed() {
				b.tab, current = tabs[i], tabs[i]
			}
		}
		switch current {
		case "Plan":
			ui.Scroll(c.Key("plan")).Grow(1).Padding(14, 16).Radius(10).Background(p.column).Children(func() {
				markdown.View(c, task.Plans[len(task.Plans)-1], &b.md)
			})
		case "Changes":
			b.changesView(c, p, task)
		default:
			logView(c, p, "log", append([]string{"› " + firstLine(task.Prompt)}, task.Log...))
		}
		switch {
		case task.Status == Running && task.rev == nil: // tell it something while it works
			replyView(c, p, b, task)
		case !started(task) && task.Status != Todo && task.SessionRef != "":
			if task.Question != nil {
				questionCard(c, p, b, task)
			}
			replyView(c, p, b, task)
		}
	})
}

func (b *board) sessionDetailView(c *ui.Context, p palette, s *Session) {
	detailPane(c, p, "session-"+s.key(), detailWidth, func() {
		st := b.sessionStatusAt(s, c.Now())
		label := map[Status]string{Running: "Working", Review: "Needs you", Done: "Done", Failed: "Failed"}[st]
		detailHeader(c, p, s.Agent, s.Model, st, label, func() { b.selectedSession = "" })
		ui.Text(c, s.Title).FontSize(17).Bold().Wrap()
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconEye).Size(12, 12).TextColor(p.muted)
			ui.Text(c, "Outside the board · read-only · last active "+ago(c.Now(), s.Updated)).FontSize(11.5).TextColor(p.muted)
		})
		pathLine(c, p, s.Dir)
		u := s.Usage
		ui.Row(c).Gap(6).Children(func() {
			if u != (Usage{}) {
				stat(c, p, "IN", tokens(u.Input))
				stat(c, p, "CACHE", tokens(u.CacheRead+u.CacheWrite))
				stat(c, p, "OUT", tokens(u.Output))
			} else {
				stat(c, p, "TOKENS", tokens(s.Tokens))
			}
		})
		if s.Agent == "claude" && !s.Working {
			if button(c, p, "take-over", "Continue on the board", iconPlay, primary).Tooltip("Make it a task: replies resume this session, in its folder").Clicked() {
				b.takeOver(s)
			}
		}
		ui.Text(c, "Drag it to Done to dismiss it until it goes on. Idle for 2 hours, it moves there by itself.").FontSize(11.5).TextColor(p.muted).Wrap()
		logView(c, p, "session-log", s.Recent)
	})
}

// ── controls ────────────────────────────────────────────────────────────────

type buttonKind int

const (
	primary buttonKind = iota
	secondary
	ghost
	danger
)

// button is the one button of the board: a fixed radius, an optional icon,
// and a press that gives.
func button(c *ui.Context, p palette, key, label string, icon *ui.SVG, kind buttonKind) ui.Element {
	return buttonIf(c, p, key, label, icon, kind, false)
}

func buttonIf(c *ui.Context, p palette, key, label string, icon *ui.SVG, kind buttonKind, disabled bool) ui.Element {
	e := ui.ButtonBase(c.Key("btn-"+key)).Label(label).Height(30).Padding(0, 12).Radius(controlRadius).Center().Disabled(disabled)
	if label == "" {
		e.Width(30).Padding(0)
	}
	fg, bg := p.ink, ui.Transparent
	hover := e.Hovered() && !disabled
	switch kind {
	case primary:
		fg, bg = ui.Hex("#13160f"), p.lime
		if hover {
			bg = p.lime.Mix(p.ink, 0.06)
		}
	case secondary:
		bg = p.pill
		if hover {
			bg = p.pill.Mix(p.ink, 0.06)
		}
	case ghost, danger:
		if kind == danger {
			fg = p.red
		}
		if hover {
			bg = fg.Alpha(0.08)
		}
	}
	if disabled {
		// mygo already halves opacity. Keep the label legible on dark panes.
		if p.ink != darkPalette.ink {
			e.Opacity(0.45)
		} else if kind == primary {
			fg, bg = p.ink, p.lime.Alpha(0.18)
		}
	}
	e.Background(bg).TextColor(fg)
	scale := float32(1)
	if e.Pressed() && !disabled {
		scale = 0.96
	}
	e.AnimatePose(ui.Pose{Scale: scale}, ui.Snappy)
	e.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(13, 13)
			}
			if label != "" {
				ui.Text(c, label).FontSize(12.5).FontWeight(600).MaxLines(1).Shrink(1).MinWidth(0)
			}
		})
	})
	return e
}

// statusDot is a colored dot; a pulsing one breathes a halo, the board's
// sign that something is at work.
func statusDot(c *ui.Context, color ui.Color, pulsing bool) {
	ui.Box(c).Size(8, 8).Children(func() {
		if pulsing {
			phase := c.Now().UnixMilli() / pulse.Milliseconds() % 2
			halo := ui.Box(c).Absolute().Top(-3).Left(-3).Size(14, 14).Radius(7).Background(color.Alpha(0.35))
			pose := ui.Pose{Scale: 0.6, Fade: 0.2}
			if phase == 1 {
				pose = ui.Pose{Scale: 1.15, Fade: 1}
			}
			halo.AnimatePose(pose, ui.Animation{Duration: pulse, Ease: ui.EaseInOut})
			c.After(pulse)
		}
		ui.Box(c).Absolute().Top(0).Left(0).Size(8, 8).Radius(4).Background(color)
	})
}

// ── formatting ──────────────────────────────────────────────────────────────

func tokens(n int) string {
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1fB", float64(n)/1e9)
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprint(n)
}

func cost(usd float64) string {
	if usd == 0 {
		return ""
	}
	return fmt.Sprintf(" · $%.2f", usd)
}

// ago is a short age: now, 9m, 23h, 2d.
func ago(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// detailWidth is the detail pane's: wider while it shows a task's diff.
func (b *board) detailWidth() float32 {
	if t := b.selected; t != nil && b.currentTab(t) == "Changes" {
		return changesWidth
	}
	return detailWidth
}

// detailTabs lists a task's tabs: its activity, its plan once there is one,
// its changes once it has a branch.
func detailTabs(t *Task) (tabs, labels []string) {
	tabs, labels = []string{"Activity"}, []string{"Activity"}
	if n := len(t.Plans); n > 0 {
		tabs, labels = append(tabs, "Plan"), append(labels, fmt.Sprintf("Plan · v%d", n))
	}
	if t.WS != nil {
		label := "Changes"
		if n := t.Changes.Files; n > 0 {
			label = fmt.Sprintf("Changes · %d", n)
		}
		tabs, labels = append(tabs, "Changes"), append(labels, label)
	}
	return tabs, labels
}

// currentTab is the tab chosen, or, until one is, the plan while it waits
// for you and the activity otherwise.
func (b *board) currentTab(t *Task) string {
	tabs, _ := detailTabs(t)
	if slices.Contains(tabs, b.tab) {
		return b.tab
	}
	if t.Status == Confirm && slices.Contains(tabs, "Plan") {
		return "Plan"
	}
	return "Activity"
}

// questionCard shows what the agent asked: an option is a reply.
func questionCard(c *ui.Context, p palette, b *board, t *Task) {
	q := t.Question
	ui.Column(c.Key("question")).Gap(8).Padding(12).Radius(10).Background(p.amber.Alpha(0.1)).InsetShadow(0, 0, 0, 1, p.amber.Alpha(0.35)).Children(func() {
		ui.Text(c, t.Agent+" asks").FontSize(10.5).Bold().LetterSpacing(0.6).TextColor(p.amber)
		ui.Text(c, q.Text).FontSize(13).Wrap().Selectable()
		if len(q.Options) > 0 {
			ui.Row(c).Gap(6).Wrap().Children(func() {
				for i, opt := range q.Options {
					if button(c, p, fmt.Sprint("option-", i), opt, nil, secondary).Clicked() {
						b.reply(t, opt)
					}
				}
			})
		}
	})
}

func replyHint(t *Task) string {
	if t.Status == Running {
		if liveAgents[t.Agent] {
			return "Tell " + t.Agent + " something while it works: it reads it at its next step"
		}
		return "Tell " + t.Agent + " something: it gets it when this turn ends"
	}
	if t.Question != nil {
		return "Answer " + t.Agent + "'s question"
	}
	if t.Status == Confirm {
		return "Reply to revise the plan, or confirm it to build"
	}
	return "Reply to " + t.Agent + ": ask for changes or the next step"
}

// otherAgentRow brings in another agent: to review at a gate, the task's
// agent revising, for up to the rounds chosen; or to take the work over in
// a task of its own, on the same branch.
func (b *board) otherAgentRow(c *ui.Context, p palette, t *Task) {
	canReview := t.Status == Review || (t.Status == Confirm && len(t.Plans) > 0)
	canHandOff := t.Status == Review || t.Status == Done
	if !canReview && !canHandOff {
		return
	}
	if b.reviewerFor != t { // another agent than the task's, at first
		b.reviewer, b.reviewerFor = agentNames[0], t
		for _, a := range agentNames {
			if a != t.Agent {
				b.reviewer = a
				break
			}
		}
	}
	ui.Column(c.Key("other-agent")).Gap(8).Padding(10).Radius(controlRadius).Background(p.column).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Another agent").FontSize(12).TextColor(p.muted).Shrink(0)
			ui.Select(c.Key("reviewer"), &b.reviewer, agentNames).Label("Another agent").Grow(1).MinWidth(0)
			if canReview {
				ui.Select(c.Key("rounds"), &b.rounds, roundChoices).Label("Rounds").Width(110)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if canReview && button(c, p, "review", "Start review", iconEye, secondary).
				Tooltip("It reviews, "+t.Agent+" revises, for up to the rounds chosen; an approval ends it early").Clicked() {
				b.review(t, b.reviewer, slices.Index(roundChoices, b.rounds)+1)
			}
			if canHandOff && button(c, p, "handoff", "Hand off", iconArrow, ghost).
				Tooltip("A new task: "+b.reviewer+" reviews and continues the work, on the same branch").Clicked() {
				b.handoff(t, b.reviewer)
			}
		})
	})
}

var roundChoices = []string{"1 round", "2 rounds", "3 rounds"}

// ── changes ─────────────────────────────────────────────────────────────────

// branchLine shows where the task's work is: its branch, what it forked
// from, and how much it changed.
func branchLine(c *ui.Context, p palette, t *Task) {
	ws := t.WS
	ui.Row(c).Gap(6).Shrink(1).MinWidth(0).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, iconBranch).Size(12, 12).TextColor(p.muted)
		base := ws.Base
		if base == "" {
			base = ws.BaseSHA[:min(8, len(ws.BaseSHA))]
		}
		ui.Text(c, ws.Branch+" ← "+base).FontSize(11.5).Font("monospace").TextColor(p.muted).Selectable().MaxLines(1).Shrink(1).MinWidth(0)
		if t.Changes.Files > 0 {
			diffStat(c, p, t.Changes.Added, t.Changes.Deleted)
		}
		if t.Merged {
			pill(c, "merged", p.brand)
		}
	}).Tooltip(ws.Worktree)
}

func diffStat(c *ui.Context, p palette, added, deleted int) {
	ui.Row(c).Gap(4).Shrink(0).Children(func() {
		ui.Text(c, fmt.Sprintf("+%d", added)).FontSize(11).Font("monospace").TextColor(p.brand)
		ui.Text(c, fmt.Sprintf("−%d", deleted)).FontSize(11).Font("monospace").TextColor(p.red)
	})
}

// diffPane is the changes tab: the branch's files against its base, and the
// diff of the one chosen. It loads off the main thread, again after a turn.
type diffPane struct {
	task    *Task
	turns   int // the task's turns when it loaded
	loading bool
	files   []fileChange
	err     string
	path    string
	state   *editor.DiffState
	note    string // why the chosen file shows no diff
	saved   uint64 // the version of the state's New on the branch
}

func (b *board) loadChanges(t *Task) {
	ws := *t.WS
	d := &diffPane{task: t, turns: t.Runs, loading: true}
	b.diff = d
	go func() {
		files, err := ws.files()
		b.update(func() {
			if b.diff != d {
				return
			}
			d.loading, d.files = false, files
			if err != nil {
				d.err = err.Error()
			}
			if len(files) > 0 {
				b.openFile(d, files[0].Path)
			}
		})
	}()
}

func (b *board) openFile(d *diffPane, path string) {
	ws := *d.task.WS
	d.path, d.state, d.note = path, nil, ""
	go func() {
		before, after, err := ws.texts(path)
		b.update(func() {
			if b.diff != d || d.path != path {
				return
			}
			switch {
			case err != nil:
				d.note = err.Error()
			case strings.ContainsRune(before, 0) || strings.ContainsRune(after, 0):
				d.note = "Binary file"
			default:
				lang := editor.LanguageFor(path)
				o, n := editor.NewBuffer(before), editor.NewBuffer(after)
				o.SetLanguage(lang)
				n.SetLanguage(lang)
				d.state = &editor.DiffState{Old: o, New: n, Layout: editor.DiffUnified}
				d.saved = n.Version()
			}
		})
	}()
}

// restore writes the file the diff shows to the task's branch, as a change
// in it was reverted. Writes go one at a time, each of the text as it is
// then.
func (b *board) restore(t *Task, d *diffPane) {
	ws, path, buf := *t.WS, d.path, d.state.New
	go func() {
		b.writing.Lock()
		var text strings.Builder
		buf.WriteTo(&text)
		ch, err := ws.restore(path, text.String())
		files, _ := ws.files()
		b.writing.Unlock()
		b.update(func() {
			if err != nil {
				t.addLog("── reverting a change in " + path + " failed: " + err.Error())
			} else {
				t.Changes, t.Merged = ch, false
				t.addLog("── you reverted a change in " + path)
				if b.diff == d {
					d.files = files
				}
			}
			b.save()
		})
	}()
}

func (b *board) changesView(c *ui.Context, p palette, t *Task) {
	if t.Status != Running && (b.diff == nil || b.diff.task != t || b.diff.turns != t.Runs) {
		b.loadChanges(t)
	}
	d := b.diff
	box := ui.Column(c.Key("changes")).Grow(1).MinHeight(0).Gap(8)
	box.Children(func() {
		switch {
		case t.Status == Running && (d == nil || d.task != t):
			ui.Text(c, "The changes show when the turn ends.").FontSize(12).TextColor(p.muted)
			return
		case d == nil || d.task != t || d.loading:
			ui.Spinner(c)
			return
		case d.err != "":
			ui.Text(c, d.err).FontSize(12).TextColor(p.red).Wrap()
			return
		case len(d.files) == 0:
			ui.Text(c, "No changes on "+t.WS.Branch+" yet.").FontSize(12).TextColor(p.muted)
			return
		}
		ui.Scroll(c.Key("files")).MaxHeight(150).Gap(2).Padding(4).Radius(controlRadius).Background(p.column).Children(func() {
			for _, f := range d.files {
				row := ui.ButtonBase(c.Key("file-"+f.Path)).Label(f.Path).FillWidth().Padding(5, 8).Radius(6).Row().Gap(8).AlignItems(ui.Center)
				switch {
				case f.Path == d.path:
					row.Background(p.pane)
				case row.Hovered():
					row.Background(p.ink.Alpha(0.05))
				}
				if row.Clicked() && f.Path != d.path {
					b.openFile(d, f.Path)
				}
				row.Children(func() {
					ui.Text(c, f.Path).FontSize(12).Font("monospace").MaxLines(1).Grow(1).Shrink(1).MinWidth(0)
					if f.Added < 0 {
						ui.Text(c, "binary").FontSize(11).TextColor(p.muted)
					} else {
						diffStat(c, p, f.Added, f.Deleted)
					}
				})
			}
		})
		frame := ui.Column(c.Key("diff")).Grow(1).MinHeight(0).Radius(controlRadius).Clip().Background(p.pane).InsetShadow(0, 0, 0, 1, p.stroke)
		frame.Children(func() {
			switch {
			case d.note != "":
				ui.Text(c, d.note).FontSize(12).TextColor(p.muted).Padding(12)
			case d.state == nil:
				ui.Spinner(c).Margin(12)
			default:
				// Revert on a change puts its old lines back, on the branch
				// too; Keep only hides it.
				d.state.HunkActions = t.Status != Running && t.rev == nil && !t.merging && !t.undoing
				editor.DiffView(c.Key("diff-"+d.path), d.state).Bind(&b.diffFocus).Grow(1).FillWidth()
				if v := d.state.New.Version(); v != d.saved {
					d.saved = v
					b.restore(t, d)
				}
			}
		})
	})
}

package main

// A card's back, as Trello's: a dialog over the board with the card's
// members, labels, dates, description, checklists and activity, and a
// column of what to add and do. Its agent's run (log, changes, replies)
// stays in the detail pane, which the back opens.

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const cardBackWidth = 780

// openCard shows a card's back.
func (bd *board) openCard(t *Task) {
	bd.cardOpen, bd.obOpen, bd.cardShown = t, "", true
	bd.editingDesc, bd.comment = false, ""
	if t.Unread {
		t.Unread = false
		bd.save()
	}
}

// openObTask shows an OpenBot task's back, reading its thread.
func (bd *board) openObTask(id string) {
	bd.cardOpen, bd.obOpen, bd.cardShown = nil, id, true
	if bd.obMsgs == nil {
		bd.obMsgs = map[string][]obMessage{}
	}
	w, path := bd.obWatcher, openBotDB()
	if w == nil {
		return
	}
	go func() {
		msgs, err := readOpenBotMessages(w, path, id)
		if err != nil {
			msgs = []obMessage{{Author: "OpenBot", Text: "Could not read the thread: " + err.Error()}}
		}
		bd.update(func() { bd.obMsgs[id] = msgs })
	}()
}

func (bd *board) cardBackView(c *ui.Context, p palette) {
	if !bd.cardShown {
		bd.cardOpen, bd.obOpen = nil, ""
		return
	}
	w, h := c.Size()
	ui.DialogBase(c.Key("card-back"), &bd.cardShown, func(backdrop, panel ui.Element) {
		backdrop.Background(p.ink.Alpha(0.4))
		panel.Width(min(cardBackWidth, w-48)).MaxHeight(h-48).Radius(14).Background(p.pane).Clip().Shadow(0, 24, 48, -12, p.ink.Alpha(0.35))
		if t := bd.cardOpen; t != nil {
			if pr := bd.project(t.Project); pr != nil {
				bd.cardBack(c, p, pr, t)
				return
			}
		}
		if t := bd.obTask(bd.obOpen); t != nil {
			bd.obBack(c, p, t)
			return
		}
		bd.cardShown = false
	})
}

func (bd *board) obTask(id string) *obTask {
	if bd.openbot == nil || id == "" {
		return nil
	}
	for _, t := range bd.openbot.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// section is a heading of the back's main column, with its icon.
func section(c *ui.Context, p palette, icon *ui.SVG, title string, extra func()) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(6, 0, 2, 0).Children(func() {
		ui.Icon(c, icon).Size(16, 16).TextColor(p.muted)
		ui.Text(c, title).FontSize(14).Bold().Grow(1)
		if extra != nil {
			extra()
		}
	})
}

// small is a heading of a group on the back: Members, Labels, Due date.
func small(c *ui.Context, p palette, s string) {
	ui.Text(c, s).FontSize(11).FontWeight(600).TextColor(p.muted)
}

func (bd *board) cardBack(c *ui.Context, p palette, pr *Project, t *Task) {
	l := pr.listOf(t)
	if t.Cover != "" {
		ui.Box(c).FillWidth().Height(96).Shrink(0).Background(p.named(t.Cover))
	}
	ui.Row(c).Padding(18, 18, 6, 22).Gap(12).AlignItems(ui.Start).Shrink(0).Children(func() {
		ui.Icon(c, iconKanban).Size(18, 18).TextColor(p.muted).Margin(4, 0, 0, 0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			title := t.Title
			if ui.EditableText(c.Key("card-title"), &title).FontSize(18).Bold().Label("Card title").Changed() && strings.TrimSpace(title) != "" {
				t.Title = strings.TrimSpace(title)
				bd.save()
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "in list").FontSize(12).TextColor(p.muted)
				names := make([]string, len(pr.Lists))
				for i, x := range pr.Lists {
					names[i] = x.Name
				}
				cur := ""
				if l != nil {
					cur = l.Name
				}
				if ui.Select(c.Key("card-list"), &cur, names).Label("List").Width(150).Disabled(started(t)).Changed() {
					for _, x := range pr.Lists {
						if x.Name == cur {
							bd.placeCard(pr, t, x, nil)
							break
						}
					}
				}
				ui.Text(c, fmt.Sprintf("#%d", t.ID)).FontSize(11).Font("monospace").TextColor(p.muted)
			})
		})
		if button(c, p, "close-card", "", iconX, ghost).Label("Close").Clicked() {
			bd.cardShown = false
		}
	})
	ui.Scroll(c.Key("card-scroll")).Grow(1).Shrink(1).MinHeight(0).Children(func() {
		ui.Row(c).Padding(4, 18, 20, 22).Gap(18).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(14).Children(func() {
				bd.cardChips(c, p, pr, t)
				bd.descriptionView(c, p, t)
				bd.agentSection(c, p, t)
				for _, cl := range slices.Clone(t.Checklists) {
					bd.checklistView(c.Key(fmt.Sprint("cl-", cl.ID)), p, pr, t, cl)
				}
				bd.activityView(c, p, t)
			})
			bd.cardSidebar(c, p, pr, t)
		})
	})
}

// cardChips are the back's groups under the title: members, labels, date.
func (bd *board) cardChips(c *ui.Context, p palette, pr *Project, t *Task) {
	if len(t.Members)+len(t.Labels) == 0 && t.Due.IsZero() {
		return
	}
	ui.Row(c).Gap(20).Wrap().Children(func() {
		if len(t.Members) > 0 {
			ui.Column(c).Gap(6).Children(func() {
				small(c, p, "Members")
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					for _, id := range t.Members {
						avatar(c.Key("m-"+id), p, bd.openbot.agent(id), 32)
					}
					add := button(c, p, "chip-add-member", "", iconPlus, secondary).Label("Add member").Size(32, 32).Radius(16)
					if add.Clicked() {
						*bd.pop("chip-members") = !*bd.pop("chip-members")
					}
					ui.Popover(c, add, bd.pop("chip-members"), func() { bd.memberPicker(c, p, pr, t) })
				})
			})
		}
		if len(t.Labels) > 0 {
			ui.Column(c).Gap(6).Children(func() {
				small(c, p, "Labels")
				ui.Row(c).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
					for _, id := range t.Labels {
						if lb := pr.label(id); lb != nil {
							labelChip(c.Key(fmt.Sprint("chip-l-", id)), p, lb, false)
						}
					}
					add := button(c, p, "chip-add-label", "", iconPlus, secondary).Label("Add label").Size(32, 28)
					if add.Clicked() {
						*bd.pop("chip-labels") = !*bd.pop("chip-labels")
					}
					ui.Popover(c, add, bd.pop("chip-labels"), func() { bd.labelPicker(c, p, pr, t) })
				})
			})
		}
		if !t.Due.IsZero() {
			ui.Column(c).Gap(6).Children(func() {
				small(c, p, "Due date")
				ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(4, 8).Radius(controlRadius).Background(p.pill).Children(func() {
					done := t.DueDone
					if ui.Checkbox(c.Key("due-done"), &done, "").Label("Mark complete").Changed() {
						t.DueDone = done
						bd.save()
					}
					ui.Text(c, t.Due.Format("Mon, Jan 2 2006")).FontSize(12.5).FontWeight(500)
					switch t.dueState(time.Now()) {
					case "done":
						pill(c, "Complete", p.brand)
					case "overdue":
						pill(c, "Overdue", p.red)
					case "soon":
						pill(c, "Due soon", p.amber)
					}
				})
			})
		}
	})
}

func (bd *board) descriptionView(c *ui.Context, p palette, t *Task) {
	sent := t.Runs > 0 || started(t)
	section(c, p, iconText, "Description", func() {
		if !sent && !bd.editingDesc && button(c, p, "edit-desc", "Edit", nil, secondary).Clicked() {
			bd.editingDesc, bd.descDraft = true, t.Prompt
		}
	})
	ui.Column(c).Padding(0, 0, 0, 26).Gap(8).Children(func() {
		if bd.editingDesc && !sent {
			ui.TextArea(c.Key("desc"), &bd.descDraft).Lines(5, 16).AutoFocus().Label("Description").
				Placeholder("Add a more detailed description: it is what the agent is asked to do.")
			ui.Row(c).Gap(8).Children(func() {
				if button(c, p, "save-desc", "Save", nil, primary).Clicked() {
					if s := strings.TrimSpace(bd.descDraft); s != "" {
						t.Prompt = s
						bd.save()
					}
					bd.editingDesc = false
				}
				if button(c, p, "cancel-desc", "Cancel", nil, ghost).Clicked() {
					bd.editingDesc = false
				}
			})
			return
		}
		if strings.TrimSpace(t.Prompt) == "" {
			ui.Text(c, "Add a more detailed description…").FontSize(13).TextColor(p.muted)
			return
		}
		box := ui.Column(c.Key("desc-view")).Padding(10, 12).Radius(controlRadius).Background(p.column)
		if !sent && box.DoubleClicked() {
			bd.editingDesc, bd.descDraft = true, t.Prompt
		}
		box.Children(func() { markdown.View(c, t.Prompt, &bd.md) })
		if sent {
			ui.Text(c, "Sent to the agent. To ask for changes, reply in the agent's details.").FontSize(11).TextColor(p.muted)
		}
	})
}

// agentSection is the card's agent: who works on it, how it stands, and the
// way to its run.
func (bd *board) agentSection(c *ui.Context, p palette, t *Task) {
	section(c, p, iconTerminal, "Agent", nil)
	ui.Column(c).Padding(0, 0, 0, 26).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			if t.Runs == 0 && !started(t) {
				agent := t.Agent
				if ui.Select(c.Key("card-agent"), &agent, agentChoices).Label("Agent").Width(130).Changed() {
					t.Agent = agent
					bd.save()
				}
			} else {
				agentLabel(c, p, t.Agent, t.Status == Running)
				if t.Model != "" {
					ui.Text(c, t.Model).FontSize(11).Font("monospace").TextColor(p.muted)
				}
			}
			pill(c, string(t.Status), p.status(t.Status))
			if u := t.spent(); u.total() > 0 {
				ui.Text(c, tokens(u.total())+" tok"+cost(u.CostUSD)).FontSize(11).Font("monospace").TextColor(p.muted)
			}
			ui.Box(c).Grow(1)
			if t.Status == Todo && buttonIf(c, p, "card-run", "Run", iconPlay, primary, t.Agent == anyAgent).Tooltip("Start the agent on this card").Clicked() {
				bd.start(t)
			}
			if button(c, p, "card-details", "Agent details", iconArrow, secondary).Tooltip("Its log, changes and replies, beside the board").Clicked() {
				bd.cardShown = false
				bd.selected, bd.selectedSession = t, ""
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconFolder).Size(12, 12).TextColor(p.muted)
			ui.Text(c, t.Dir).FontSize(11).Font("monospace").TextColor(p.muted).MaxLines(1).Shrink(1).MinWidth(0)
		})
		if t.Question != nil && !started(t) {
			ui.Text(c, "The agent asked you something: answer it in the agent's details.").FontSize(12).TextColor(p.amber)
		}
		if r := strings.TrimSpace(t.Result); r != "" {
			ui.Column(c).Padding(10, 12).Radius(controlRadius).Background(p.column).MaxHeight(260).Children(func() {
				ui.Scroll(c).Children(func() { markdown.View(c, r, &bd.md) })
			})
		}
		if t.Err != "" {
			ui.Text(c, t.Err).FontSize(12).TextColor(p.red).Wrap()
		}
	})
}

func (bd *board) checklistView(c *ui.Context, p palette, pr *Project, t *Task, cl *Checklist) {
	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(6, 0, 2, 0).Children(func() {
			ui.Icon(c, iconCheck).Size(16, 16).TextColor(p.muted)
			title := cl.Title
			if ui.EditableText(c.Key("cl-title"), &title).FontSize(14).Bold().Label("Checklist title").Grow(1).Changed() && strings.TrimSpace(title) != "" {
				cl.Title = strings.TrimSpace(title)
				bd.save()
			}
			if button(c, p, "cl-delete", "Delete", nil, secondary).Clicked() {
				t.Checklists = slices.DeleteFunc(t.Checklists, func(x *Checklist) bool { return x == cl })
				bd.save()
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 0, 0, 26).Children(func() {
			pct := cl.progress()
			ui.Text(c, fmt.Sprintf("%.0f%%", pct*100)).FontSize(11).TextColor(p.muted).Width(30).FontFeatures("tnum")
			ui.Progress(c, pct).Grow(1).Label("Checklist progress")
		})
		for _, it := range slices.Clone(cl.Items) {
			row := ui.Row(c.Key(fmt.Sprint("it-", it.ID))).Gap(8).AlignItems(ui.Center).Padding(3, 4).Margin(0, 0, 0, 22).Radius(controlRadius)
			hover := row.Hovered()
			if hover {
				row.Background(p.ink.Alpha(0.04))
			}
			row.Children(func() {
				done := it.Done
				if ui.Checkbox(c, &done, "").Label(it.Text).Changed() {
					it.Done = done
					bd.save()
				}
				text := it.Text
				e := ui.EditableText(c.Key("it-text"), &text).FontSize(13).Label("Item").Grow(1)
				if it.Done {
					e.Strikethrough().TextColor(p.muted)
				}
				if e.Changed() && strings.TrimSpace(text) != "" {
					it.Text = strings.TrimSpace(text)
					bd.save()
				}
				if hover && button(c, p, "it-del", "", iconTrash, ghost).Label("Delete item").Clicked() {
					cl.Items = slices.DeleteFunc(cl.Items, func(x *CheckItem) bool { return x == it })
					bd.save()
				}
			})
		}
		if bd.itemDrafts == nil {
			bd.itemDrafts = map[int]string{}
		}
		draft := bd.itemDrafts[cl.ID]
		in := ui.TextInput(c.Key("it-new"), &draft).Placeholder("Add an item").Label("Add an item").Margin(0, 0, 0, 26)
		bd.itemDrafts[cl.ID] = draft
		if in.Submitted() && strings.TrimSpace(draft) != "" {
			cl.Items = append(cl.Items, &CheckItem{ID: pr.next(), Text: strings.TrimSpace(draft)})
			bd.itemDrafts[cl.ID] = ""
			bd.save()
		}
	})
}

// activityView is the card's comments, newest first, and with details its
// agent's log.
func (bd *board) activityView(c *ui.Context, p palette, t *Task) {
	section(c, p, iconComment, "Activity", func() {
		label := "Show details"
		if bd.showDetails {
			label = "Hide details"
		}
		if button(c, p, "activity-details", label, nil, secondary).Clicked() {
			bd.showDetails = !bd.showDetails
		}
	})
	ui.Column(c).Padding(0, 0, 0, 26).Gap(10).Children(func() {
		ui.TextArea(c.Key("comment"), &bd.comment).Lines(1, 6).Placeholder("Write a comment…").Label("Comment").Radius(controlRadius)
		if strings.TrimSpace(bd.comment) != "" {
			if button(c, p, "save-comment", "Save", nil, primary).Clicked() {
				t.Comments = append(t.Comments, Comment{At: time.Now(), Text: strings.TrimSpace(bd.comment)})
				bd.comment = ""
				bd.save()
			}
		}
		for i := len(t.Comments) - 1; i >= 0; i-- {
			cm := t.Comments[i]
			ui.Column(c.Key(fmt.Sprint("cm-", i))).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "You").FontSize(12.5).Bold()
					ui.Text(c, cm.At.Format("Jan 2, 15:04")).FontSize(11).TextColor(p.muted)
					ui.Box(c).Grow(1)
					if button(c, p, "cm-del", "", iconTrash, ghost).Label("Delete comment").Clicked() {
						t.Comments = slices.Delete(t.Comments, i, i+1)
						bd.save()
					}
				})
				ui.Column(c).Padding(8, 12).Radius(controlRadius).Background(p.card).InsetShadow(0, 0, 0, 1, p.stroke).Children(func() {
					markdown.View(c, cm.Text, &bd.md)
				})
			})
		}
		if bd.showDetails && len(t.Log) > 0 {
			lines := t.Log[max(0, len(t.Log)-40):]
			ui.Column(c).Padding(8, 10).Radius(controlRadius).Background(p.column).Gap(2).Children(func() {
				for i, s := range lines {
					ui.Text(c.Key(fmt.Sprint("log-", i)), s).FontSize(11).Font("monospace").TextColor(p.muted).Wrap()
				}
			})
		}
	})
}

// cardSidebar is the back's column of what to add and do.
func (bd *board) cardSidebar(c *ui.Context, p palette, pr *Project, t *Task) {
	ui.Column(c).Width(172).Shrink(0).Gap(6).Children(func() {
		small(c, p, "Add to card")
		side := func(key, label string, icon *ui.SVG, panel func()) {
			e := button(c, p, "side-"+key, label, icon, secondary).FillWidth().Justify(ui.Start)
			if e.Clicked() {
				*bd.pop(key) = !*bd.pop(key)
			}
			ui.Popover(c, e, bd.pop(key), panel)
		}
		side("members", "Members", iconUsers, func() { bd.memberPicker(c, p, pr, t) })
		side("labels", "Labels", iconTag, func() { bd.labelPicker(c, p, pr, t) })
		if button(c, p, "side-checklist", "Checklist", iconCheck, secondary).FillWidth().Justify(ui.Start).Clicked() {
			t.Checklists = append(t.Checklists, &Checklist{ID: pr.next(), Title: "Checklist"})
			bd.save()
		}
		side("dates", "Dates", iconCalendar, func() { bd.datePicker(c, p, t) })
		side("cover", "Cover", iconImage, func() { bd.coverPicker(c, p, t) })
		ui.Box(c).Height(8)
		small(c, p, "Actions")
		side("move", "Move", iconArrow, func() { bd.movePicker(c, p, pr, t) })
		if t.Status == Todo && button(c, p, "side-run", "Run agent", iconPlay, secondary).FillWidth().Justify(ui.Start).Clicked() && t.Agent != anyAgent {
			bd.start(t)
		}
		if buttonIf(c, p, "side-archive", "Archive", iconArchive, secondary, started(t)).FillWidth().Justify(ui.Start).
			Tooltip("Hide the card from the boards; it keeps its branch").Clicked() {
			t.Archived = true
			bd.cardShown = false
			bd.save()
		}
	})
}

func pickerTitle(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(13).Bold().Padding(0, 0, 6, 0).FillWidth()
}

// memberPicker chooses a card's members among the board's OpenBot agents.
func (bd *board) memberPicker(c *ui.Context, p palette, pr *Project, t *Task) {
	ui.Column(c).Width(260).Gap(2).Padding(4).Children(func() {
		pickerTitle(c, "Members")
		if len(pr.Agents) == 0 {
			ui.Text(c, "The board has no members: add OpenBot agents in Edit board.").FontSize(12).TextColor(p.muted).Wrap()
			return
		}
		small(c, p, "Board members")
		for _, id := range pr.Agents {
			a := bd.openbot.agent(id)
			name := id
			if a != nil {
				name = a.Name
			}
			row := ui.ButtonBase(c.Key("pick-m-"+id)).Label(name).FillWidth().Padding(5, 6).Radius(controlRadius).Gap(8).AlignItems(ui.Center)
			if row.Hovered() {
				row.Background(p.ink.Alpha(0.05))
			}
			if row.Clicked() {
				t.toggleMember(id)
				bd.save()
			}
			row.Children(func() {
				avatar(c, p, a, 28)
				ui.Text(c, name).FontSize(13).Grow(1).MaxLines(1)
				if t.hasMember(id) {
					ui.Icon(c, iconCheck).Size(14, 14).TextColor(p.brand)
				}
			})
		}
	})
}

// labelPicker toggles a card's labels, and names and makes the board's.
func (bd *board) labelPicker(c *ui.Context, p palette, pr *Project, t *Task) {
	ui.Column(c).Width(280).Gap(4).Padding(4).Children(func() {
		pickerTitle(c, "Labels")
		for _, lb := range pr.Labels {
			ui.Row(c.Key(fmt.Sprint("pick-l-", lb.ID))).Gap(8).AlignItems(ui.Center).Children(func() {
				on := t.hasLabel(lb.ID)
				if ui.Checkbox(c, &on, "").Label(cmpOr(lb.Name, capitalize(lb.Color))).Changed() {
					t.toggleLabel(lb.ID)
					bd.save()
				}
				name := lb.Name
				chip := ui.Row(c).Grow(1).Height(30).Radius(4).Background(p.named(lb.Color)).Padding(0, 10).AlignItems(ui.Center)
				chip.Children(func() {
					in := ui.EditableText(c.Key("l-name"), &name).FontSize(12.5).FontWeight(600).TextColor(onColor).Label("Label name").Grow(1)
					if name == "" && lb.Name == "" {
						in.Placeholder("Double-click to name it")
					}
					if in.Changed() {
						lb.Name = strings.TrimSpace(name)
						bd.save()
					}
				})
				if button(c, p, "l-del", "", iconTrash, ghost).Label("Delete label").Clicked() {
					pr.Labels = slices.DeleteFunc(pr.Labels, func(x *Label) bool { return x == lb })
					for _, o := range bd.Tasks {
						o.Labels = slices.DeleteFunc(o.Labels, func(id int) bool { return id == lb.ID })
					}
					bd.save()
				}
			})
		}
		ui.Row(c).Gap(4).Wrap().Padding(6, 0, 0, 0).Children(func() {
			for _, col := range labelColors {
				sw := ui.ButtonBase(c.Key("new-l-"+col)).Label("New "+col+" label").Size(24, 18).Radius(4).Background(p.named(col)).Tooltip("Create a " + col + " label")
				if sw.Clicked() {
					lb := pr.addLabel("", col)
					t.toggleLabel(lb.ID)
					bd.save()
				}
			}
		})
	})
}

func (bd *board) datePicker(c *ui.Context, p palette, t *Task) {
	ui.Column(c).Width(260).Gap(8).Padding(4).Children(func() {
		pickerTitle(c, "Dates")
		due := t.Due
		if due.IsZero() {
			due = time.Now().Add(24 * time.Hour)
		}
		small(c, p, "Due date")
		if ui.DateInput(c.Key("due"), &due).Label("Due date").FillWidth().Changed() {
			t.Due = time.Date(due.Year(), due.Month(), due.Day(), 18, 0, 0, 0, time.Local)
			bd.save()
		}
		ui.Row(c).Gap(8).Children(func() {
			if t.Due.IsZero() && button(c, p, "due-set", "Save", nil, primary).Clicked() {
				t.Due = time.Date(due.Year(), due.Month(), due.Day(), 18, 0, 0, 0, time.Local)
				*bd.pop("dates") = false
				bd.save()
			}
			if !t.Due.IsZero() && button(c, p, "due-remove", "Remove", nil, secondary).Clicked() {
				t.Due, t.DueDone = time.Time{}, false
				*bd.pop("dates") = false
				bd.save()
			}
		})
	})
}

func (bd *board) coverPicker(c *ui.Context, p palette, t *Task) {
	ui.Column(c).Width(240).Gap(8).Padding(4).Children(func() {
		pickerTitle(c, "Cover")
		ui.Row(c).Gap(6).Wrap().Children(func() {
			for _, col := range labelColors {
				sw := ui.ButtonBase(c.Key("cover-"+col)).Label(col+" cover").Size(40, 28).Radius(4).Background(p.named(col))
				if t.Cover == col {
					sw.InsetShadow(0, 0, 0, 2, p.ink)
				}
				if sw.Clicked() {
					t.Cover = col
					bd.save()
				}
			}
		})
		if t.Cover != "" && button(c, p, "cover-remove", "Remove cover", nil, secondary).FillWidth().Clicked() {
			t.Cover = ""
			bd.save()
		}
	})
}

// movePicker moves a card to another list, or another board.
func (bd *board) movePicker(c *ui.Context, p palette, pr *Project, t *Task) {
	ui.Column(c).Width(260).Gap(8).Padding(4).Children(func() {
		pickerTitle(c, "Move card")
		boards := []string{}
		for _, x := range bd.Projects {
			boards = append(boards, x.Name)
		}
		cur := pr.Name
		if ui.Select(c.Key("move-board"), &cur, boards).Label("Board").FillWidth().Disabled(started(t)).Changed() {
			for _, x := range bd.Projects {
				if x.Name == cur && x != pr {
					t.Project, t.List, t.Labels = x.ID, 0, nil // labels are the board's
					t.Members = slices.DeleteFunc(t.Members, func(id string) bool { return !x.hasAgent(id) })
					bd.cardShown = false
					bd.save()
				}
			}
		}
		lists := []string{}
		for _, x := range pr.Lists {
			lists = append(lists, x.Name)
		}
		cl := ""
		if l := pr.listOf(t); l != nil {
			cl = l.Name
		}
		if ui.Select(c.Key("move-list"), &cl, lists).Label("List").FillWidth().Disabled(started(t)).Changed() {
			for _, x := range pr.Lists {
				if x.Name == cl {
					bd.placeCard(pr, t, x, nil)
				}
			}
		}
		if started(t) {
			ui.Text(c, "A card moves once its agent stops.").FontSize(11).TextColor(p.muted)
		}
	})
}

// ── an OpenBot task's back ──────────────────────────────────────────────────

func (bd *board) obBack(c *ui.Context, p palette, t *obTask) {
	o := bd.openbot
	ch := o.channel(t.Channel)
	ui.Row(c).Padding(18, 18, 6, 22).Gap(12).AlignItems(ui.Start).Shrink(0).Children(func() {
		ui.Icon(c, iconHash).Size(18, 18).TextColor(p.muted).Margin(4, 0, 0, 0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, obTitle(t)).FontSize(18).Bold().Wrap()
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if ch != nil {
					ui.Text(c, "in #"+ch.Name).FontSize(12).TextColor(p.muted)
				}
				pill(c, t.State, p.status(obStatus(t.State)))
				ui.Row(c).Gap(4).AlignItems(ui.Center).Tooltip("Read-only: work on it in OpenBot").Children(func() {
					ui.Icon(c, iconEye).Size(12, 12).TextColor(p.muted)
					ui.Text(c, "From OpenBot").FontSize(11.5).TextColor(p.muted)
				})
			})
		})
		if button(c, p, "close-ob", "", iconX, ghost).Label("Close").Clicked() {
			bd.cardShown = false
		}
	})
	ui.Scroll(c.Key("ob-scroll")).Grow(1).Shrink(1).MinHeight(0).Children(func() {
		ui.Column(c).Padding(4, 18, 20, 22).Gap(14).Children(func() {
			ui.Row(c).Gap(24).Wrap().Children(func() {
				if a := o.agent(t.Owner); a != nil {
					ui.Column(c).Gap(6).Children(func() {
						small(c, p, "Owner")
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							avatar(c, p, a, 32)
							ui.Column(c).Children(func() {
								ui.Text(c, a.Name).FontSize(13).FontWeight(600)
								ui.Text(c, a.Provider+" · "+a.Model).FontSize(11).Font("monospace").TextColor(p.muted)
							})
						})
					})
				}
				if !t.Created.IsZero() {
					ui.Column(c).Gap(6).Children(func() {
						small(c, p, "Created")
						ui.Text(c, t.Created.Local().Format("Jan 2, 15:04")).FontSize(13)
					})
				}
				if !t.Updated.IsZero() {
					ui.Column(c).Gap(6).Children(func() {
						small(c, p, "Last activity")
						ui.Text(c, ago(t.Updated)+" ago").FontSize(13)
					})
				}
				if t.Tokens > 0 {
					ui.Column(c).Gap(6).Children(func() {
						small(c, p, "Spent")
						ui.Text(c, tokens(t.Tokens)+" tok"+cost(t.CostUSD)).FontSize(13).Font("monospace")
					})
				}
			})
			section(c, p, iconText, "Instruction", nil)
			ui.Column(c).Padding(10, 12).Margin(0, 0, 0, 26).Radius(controlRadius).Background(p.column).Children(func() {
				markdown.View(c, plainMentions(t.Instruction), &bd.md)
			})
			if t.Expected != "" {
				ui.Text(c, "Expected: "+t.Expected).FontSize(12).TextColor(p.muted).Wrap().Padding(0, 0, 0, 26)
			}
			if len(t.Deps) > 0 || t.Parent != "" && t.Parent != t.ID {
				section(c, p, iconLink, "Related tasks", nil)
				ui.Column(c).Padding(0, 0, 0, 26).Gap(4).Children(func() {
					rel := func(prefix, id string) {
						if x := bd.obTask(id); x != nil {
							row := ui.ButtonBase(c.Key(prefix+id)).Label(obTitle(x)).Padding(4, 6).Radius(controlRadius).Gap(6).AlignItems(ui.Center)
							if row.Hovered() {
								row.Background(p.ink.Alpha(0.05))
							}
							if row.Clicked() {
								bd.openObTask(id)
							}
							row.Children(func() {
								ui.Text(c, prefix).FontSize(11.5).TextColor(p.muted)
								ui.Text(c, obTitle(x)).FontSize(12.5).MaxLines(1)
								pill(c, x.State, p.status(obStatus(x.State)))
							})
						}
					}
					if t.Parent != "" && t.Parent != t.ID {
						rel("Part of", t.Parent)
					}
					for _, d := range t.Deps {
						rel("Waits on", d)
					}
				})
			}
			if t.Error != "" {
				ui.Text(c, t.Error).FontSize(12).TextColor(p.red).Wrap().Padding(0, 0, 0, 26)
			}
			section(c, p, iconComment, "Activity", nil)
			ui.Column(c).Padding(0, 0, 0, 26).Gap(10).Children(func() {
				msgs, ok := bd.obMsgs[t.ID]
				if !ok {
					ui.Text(c, "Reading the thread…").FontSize(12).TextColor(p.muted)
					return
				}
				if len(msgs) == 0 {
					ui.Text(c, "No messages.").FontSize(12).TextColor(p.muted)
				}
				for i := len(msgs) - 1; i >= 0; i-- {
					m := msgs[i]
					ui.Row(c.Key(fmt.Sprint("obm-", i))).Gap(10).AlignItems(ui.Start).Children(func() {
						var a *obAgent
						if m.Agent {
							for _, x := range o.Agents {
								if x.Name == m.Author {
									a = x
								}
							}
						}
						if a != nil {
							avatar(c, p, a, 28)
						} else {
							ui.Box(c).Size(28, 28).Radius(14).Background(p.pill).Center().Children(func() {
								ui.Text(c, initials(cmpOr(m.Author, "?"))).FontSize(11).FontWeight(650)
							})
						}
						ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, cmpOr(m.Author, "Someone")).FontSize(12.5).Bold()
								if !m.At.IsZero() {
									ui.Text(c, m.At.Local().Format("Jan 2, 15:04")).FontSize(11).TextColor(p.muted)
								}
							})
							ui.Column(c).Padding(8, 12).Radius(controlRadius).Background(p.card).InsetShadow(0, 0, 0, 1, p.stroke).Children(func() {
								markdown.View(c, plainMentions(m.Text), &bd.md)
							})
						})
					})
				}
			})
		})
	})
}

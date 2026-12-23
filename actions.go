package main

import "github.com/egoist/mygo/ui"

type cardAction struct {
	label string
	run   func()
}

// The same actions sit on the card and at the top of its menu.
func (b *board) actions(i boardItem, column Status) []cardAction {
	var actions []cardAction
	add := func(label string, run func()) {
		actions = append(actions, cardAction{label, run})
	}
	if t := i.task; t != nil {
		if pendingQuestion(t) {
			return nil // open the task to answer
		}
		switch t.Status {
		case Todo:
			label := "Run"
			if t.Runs > 0 {
				label = "Start over"
			}
			add(label, func() { b.start(t) })
		case Running:
			add("Stop", func() { b.stop(t) })
		case Queued:
			add("Cancel", func() { b.stop(t) })
		case Confirm:
			if len(t.Plans) > 0 {
				add("Confirm plan", func() { b.confirm(t) })
			}
		case Review:
			add("Mark done", func() { b.move(t, Done) })
		}
	} else if s := i.session; !s.Working {
		if s.Agent == "claude" && s.ID != "" {
			add("Continue on the board", func() { b.takeOver(s) })
		}
		if column != Done {
			add("Dismiss", func() { b.moveSession(s, Done) })
		}
	}
	return actions
}

func (b *board) openItem(i boardItem) {
	if i.task != nil {
		b.open(i.task)
	} else {
		b.selected, b.selectedSession = nil, i.session.key()
	}
}

func (b *board) cardMenu(m *ui.Menu, i boardItem, column Status) {
	if m.Item("Open").Chosen() {
		b.openItem(i)
	}
	for _, action := range b.actions(i, column) {
		if m.Item(action.label).Chosen() {
			action.run()
		}
	}
	t := i.task
	var title, dir, agent string
	if t != nil {
		title, dir, agent = t.Title, t.Dir, t.Agent
		b.workspaceMenu(m, t)
	} else {
		title, dir, agent = i.session.Title, i.session.Dir, i.session.Agent
	}
	m.Submenu("Copy", func(m *ui.Menu) {
		copyItem := func(label, text string) {
			if text != "" && m.Item(label).Chosen() && b.copyText != nil {
				b.copyText(text)
			}
		}
		copyItem("Title", title)
		copyItem("Folder", dir)
		if t != nil {
			if t.WS != nil {
				copyItem("Branch", t.WS.Branch)
			}
			copyItem("PR link", t.PR)
		}
	})
	m.Separator()
	if dir != "" && m.Item("Show only this project").Chosen() {
		b.project = dir
	}
	if agent != "" && m.Item("Show only this agent").Chosen() {
		b.filter = agent
	}
	if t == nil {
		return
	}
	label := "Mark as unread"
	if t.Unread {
		label = "Mark as read"
	}
	if m.Item(label).Chosen() {
		t.Unread = !t.Unread
		if t.Unread && b.selected == t {
			b.selected = nil // looking at it would immediately read it again
		}
		b.saveAfterFrame()
	}
	if !started(t) {
		m.Submenu("Move to", func(m *ui.Menu) {
			for _, s := range []Status{Todo, Review, Done} {
				if s != column && m.Item(string(s)).Chosen() {
					b.move(t, s)
				}
			}
		})
	}
}

func (b *board) workspaceMenu(m *ui.Menu, t *Task) {
	busy := t.workspaceBusy()
	if canMerge(t) && m.Item("Merge into "+t.WS.Base).Disabled(busy).Chosen() {
		b.merge(t)
	}
	if canPublish(t) {
		label := "Open PR"
		if t.PR != "" {
			label = "Update PR"
		}
		if m.Item(label).Disabled(busy).Chosen() {
			b.publish(t)
		}
	}
	if t.Dir != "" {
		m.Separator()
		for _, app := range []launcher{editorApp(), terminalApp()} {
			if m.Item("Open in " + app.Name).Chosen() {
				b.openFolder(t, app)
			}
		}
	}
}

func (t *Task) workDir() string {
	if t.WS != nil {
		return t.WS.Dir()
	}
	return t.Dir
}

func (b *board) openFolder(t *Task, app launcher) {
	dir := t.workDir()
	go func() {
		if err := app.open(dir); err != nil {
			b.update(func() { t.addLog("✗ opening it in " + app.Name + ": " + err.Error()) })
		}
	}()
}

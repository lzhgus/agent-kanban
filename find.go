package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const pageSize = 50

// A column is a view of the board. Sorting it leaves the order Auto uses alone.
type column struct {
	status                Status
	items                 []boardItem
	hidden, older, queued int
}

func boardSummary(cols []column) string {
	var running, queued, waiting int
	for _, col := range cols {
		switch col.status {
		case Running:
			running, queued = len(col.items)-col.queued, col.queued
		case Review:
			waiting = len(col.items)
		}
	}
	summary := fmt.Sprintf("%d running", running)
	if queued > 0 {
		summary += fmt.Sprintf(" · %d queued", queued)
	}
	return summary + fmt.Sprintf(" · %d need you", waiting)
}

type boardItem struct {
	task    *Task
	session *Session
	at      time.Time
}

// Running tasks and blocked reviews lead their columns, oldest first.
func (i boardItem) oldestFirst(s Status) bool {
	return i.task != nil && (s == Running || s == Review && (i.task.Status == Confirm || pendingQuestion(i.task)))
}

func (i boardItem) matches(words []string) bool {
	if len(words) == 0 {
		return true
	}
	var text string
	if t := i.task; t != nil {
		text = strings.Join([]string{t.Title, t.Prompt, t.Agent, t.Model, t.Dir, t.PR, "#" + strconv.Itoa(t.ID)}, " ")
		if t.WS != nil {
			text += " " + t.WS.Branch
		}
	} else {
		s := i.session
		text = strings.Join([]string{s.Title, s.Agent, s.Model, s.Dir}, " ")
	}
	text = strings.ToLower(text)
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func (b *board) filtered() bool {
	return b.filter != "" || b.project != "" || strings.TrimSpace(b.search) != ""
}

func (b *board) clearFilters() {
	b.filter, b.project, b.search = "", "", ""
}

func (b *board) items(s Status, now time.Time) column {
	col := column{status: s}
	words := strings.Fields(strings.ToLower(b.search))
	window := 7 * 24 * time.Hour
	switch b.DoneWindow {
	case "24h":
		window = 24 * time.Hour
	case "All":
		window = 0
	}
	add := func(i boardItem, agent, dir string) {
		switch {
		case b.filter != "" && b.filter != agent, b.project != "" && b.project != dir, !i.matches(words):
			col.hidden++
		case s == Done && window > 0 && !i.at.IsZero() && now.Sub(i.at) > window:
			col.older++
		default:
			col.items = append(col.items, i)
		}
	}
	for _, t := range b.Tasks {
		if t.Status == s || s == Review && t.Status == Confirm {
			add(boardItem{task: t, at: t.Since}, t.Agent, t.Dir)
		}
	}
	if s == Todo {
		return col
	}
	for _, sess := range b.sessions {
		if b.sessionStatusAt(sess, now) == s {
			add(boardItem{session: sess, at: sess.Updated}, sess.Agent, sess.Dir)
		}
	}
	slices.SortStableFunc(col.items, func(a, b boardItem) int {
		first := a.oldestFirst(s)
		if first != b.oldestFirst(s) {
			if first {
				return -1
			}
			return 1
		}
		// Keep undated tasks from older boards just behind blocked reviews.
		if s == Review && !first {
			legacyA := a.task != nil && a.at.IsZero()
			legacyB := b.task != nil && b.at.IsZero()
			if legacyA != legacyB {
				if legacyA {
					return -1
				}
				return 1
			}
		}
		if first && !a.at.IsZero() && !b.at.IsZero() {
			return a.at.Compare(b.at)
		}
		return b.at.Compare(a.at) // unknown ages last in either direction
	})
	if s == Running {
		n := len(col.items)
		for _, t := range b.queue {
			add(boardItem{task: t, at: t.Since}, t.Agent, t.Dir)
		}
		col.queued = len(col.items) - n
	}
	return col
}

type projectChoice struct {
	dir, name string
	count     int
}

// ponytail: a project is a folder, even when two belong to one repository.
func (b *board) projects() []projectChoice {
	counts := map[string]int{}
	for _, t := range b.Tasks {
		counts[t.Dir]++
	}
	for _, s := range b.sessions {
		counts[s.Dir]++
	}
	delete(counts, "")
	names := map[string]int{}
	for dir := range counts {
		names[filepath.Base(dir)]++
		names[filepath.Join(filepath.Base(filepath.Dir(dir)), filepath.Base(dir))]++
	}
	var choices []projectChoice
	for dir, n := range counts {
		name := filepath.Base(dir)
		if names[name] > 1 {
			name = filepath.Join(filepath.Base(filepath.Dir(dir)), name)
			if names[name] > 1 {
				name = dir
			}
		}
		choices = append(choices, projectChoice{dir, name, n})
	}
	slices.SortFunc(choices, func(a, b projectChoice) int {
		return cmp.Or(strings.Compare(a.name, b.name), strings.Compare(a.dir, b.dir))
	})
	return choices
}

func (p projectChoice) label() string { return fmt.Sprintf("%s (%d)", p.name, p.count) }

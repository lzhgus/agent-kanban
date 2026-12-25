package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// A landing follows the card even while a filter or a folded column hides it.
type landing struct {
	column   Status
	waiting  bool
	question bool
	at       time.Time
}

func taskLanding(t *Task) landing {
	col := t.Status
	switch col {
	case Queued:
		col = Running
	case Confirm:
		col = Review
	}
	question := pendingQuestion(t)
	return landing{column: col, waiting: t.Status == Confirm || question, question: question}
}

func (b *board) trackLandings(now time.Time) {
	next := make(map[any]landing, len(b.Tasks)+len(b.sessions))
	track := func(key any, l landing) {
		if prev, ok := b.landings[key]; ok {
			switch {
			case l.column != prev.column, l.waiting && !prev.waiting, l.question && !prev.question:
				l.at = now
			case l.waiting == prev.waiting:
				l.at = prev.at
			}
		}
		next[key] = l
	}
	for _, t := range b.Tasks {
		track(t, taskLanding(t))
	}
	for _, s := range b.sessions {
		track(s.key(), landing{column: b.sessionStatusAt(s, now)})
	}
	b.landings = next
}

func (l landing) color(c *ui.Context, p palette) ui.Color {
	if l.at.IsZero() {
		return ui.Transparent
	}
	color := p.brand
	period, count := 900*time.Millisecond, 1
	switch {
	case l.waiting:
		color = p.amber
		period, count = 1400*time.Millisecond, 2
	case l.column == Failed:
		color = p.red
	case l.column == Done:
		color = c.Theme().Success
	}
	elapsed := c.Now().Sub(l.at)
	left := period*time.Duration(count) - elapsed
	if left <= 0 {
		return ui.Transparent
	}
	if c.Preferences().ReduceMotion {
		c.After(left)
		return color
	}
	c.AnimationFrame()
	phase := float32(elapsed%period) / float32(period)
	return color.Alpha(1 - ui.EaseInOut(phase))
}

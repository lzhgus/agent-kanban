package main

// OpenBot, read-only: its agents, its channels and their tasks, from the
// app's database, which it keeps as projections of its events. The board
// never writes to it; a task is filed in OpenBot from OpenBot.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// obAgent is one of OpenBot's agents.
type obAgent struct {
	ID       string
	Name     string
	Title    string
	Model    string
	Provider string // "claude", "codex", …
	Dir      string // its workspace, where its CLI's sessions run
	Hue      int    // its avatar's hue, in degrees
}

// obChannel is one of OpenBot's channels.
type obChannel struct {
	ID       string
	Name     string
	Members  []string // agent ids
	Lead     string
	Hue      int
	Archived bool
}

// obTask is a task of a channel.
type obTask struct {
	ID          string
	Channel     string
	Owner       string // agent id
	Parent      string
	Instruction string
	Expected    string
	State       string // "waiting", "running", "completed", "failed", …
	Error       string
	Deps        []string
	Created     time.Time
	Updated     time.Time
	Messages    int
	Tokens      int
	CostUSD     float64
}

// obMessage is a message of a task's thread.
type obMessage struct {
	Author string
	Agent  bool
	At     time.Time
	Text   string
}

// openBot is what the board last read of OpenBot.
type openBot struct {
	Agents   []*obAgent
	Channels []*obChannel
	Tasks    []*obTask
	Err      string // why it could not be read; "" when it was
	At       time.Time
}

func (o *openBot) agent(id string) *obAgent {
	if o == nil {
		return nil
	}
	for _, a := range o.Agents {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (o *openBot) channel(id string) *obChannel {
	if o == nil {
		return nil
	}
	for _, c := range o.Channels {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// agentOfDir is the agent whose workspace holds dir; nil for none.
func (o *openBot) agentOfDir(dir string) *obAgent {
	if o == nil || dir == "" {
		return nil
	}
	for _, a := range o.Agents {
		if a.Dir != "" && (dir == a.Dir || strings.HasPrefix(dir, a.Dir+string(filepath.Separator))) {
			return a
		}
	}
	return nil
}

// openBotDB is where OpenBot keeps its database.
func openBotDB() string {
	if p := os.Getenv("AGENT_KANBAN_OPENBOT_DB"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "OpenBot", "openbot.db")
}

// openBotReader reads OpenBot's database again when it changes.
type openBotReader struct {
	w     *watcher // for its sqlite3
	path  string
	stamp time.Time // the database's and its log's last change, as read
	last  *openBot
}

func newOpenBotReader(w *watcher) *openBotReader {
	return &openBotReader{w: w, path: openBotDB()}
}

// read gives what OpenBot holds, and whether it changed since the last
// read; nil when OpenBot is not installed.
func (r *openBotReader) read() (*openBot, bool) {
	st, err := os.Stat(r.path)
	if err != nil {
		changed := r.last != nil
		r.last = nil
		return nil, changed
	}
	stamp := st.ModTime()
	if wal, err := os.Stat(r.path + "-wal"); err == nil && wal.ModTime().After(stamp) {
		stamp = wal.ModTime()
	}
	if r.last != nil && stamp.Equal(r.stamp) {
		return r.last, false
	}
	o := readOpenBot(r.w, r.path)
	if o.Err == "" {
		r.stamp = stamp
	}
	r.last = o
	return o, true
}

func readOpenBot(w *watcher, path string) *openBot {
	o := &openBot{At: time.Now()}
	var agents []struct {
		ID, Name, Title, Model, Provider, Dir string
		Hue                                   int
	}
	err := w.query(path, `select agent_id as ID, coalesce(json_extract(agent_json,'$.name'),'') as Name,
		coalesce(json_extract(agent_json,'$.title'),'') as Title, model as Model,
		coalesce(json_extract(agent_json,'$.provider'),'') as Provider,
		coalesce(json_extract(agent_json,'$.workspacePath'),'') as Dir,
		coalesce(json_extract(agent_json,'$.avatarHue'),0) as Hue
		from projection_agents order by sort_order`, &agents)
	if err != nil {
		o.Err = firstLine(err.Error())
		return o
	}
	for _, a := range agents {
		o.Agents = append(o.Agents, &obAgent{ID: a.ID, Name: a.Name, Title: a.Title, Model: a.Model, Provider: a.Provider, Dir: a.Dir, Hue: a.Hue})
	}
	var channels []struct {
		ID, Name, Members, Lead string
		Hue                     int
		Archived                int
	}
	err = w.query(path, `select channel_id as ID, coalesce(json_extract(channel_json,'$.name'),'') as Name,
		coalesce(json_extract(channel_json,'$.members'),'[]') as Members,
		coalesce(json_extract(channel_json,'$.leadAgentId'),'') as Lead,
		coalesce(json_extract(channel_json,'$.icon.hue'),0) as Hue,
		coalesce(json_extract(channel_json,'$.archived'),0) as Archived
		from projection_channels`, &channels)
	if err != nil {
		o.Err = firstLine(err.Error())
		return o
	}
	for _, c := range channels {
		ch := &obChannel{ID: c.ID, Name: c.Name, Lead: c.Lead, Hue: c.Hue, Archived: c.Archived != 0}
		var members []struct{ AgentID string }
		json.Unmarshal([]byte(c.Members), &members)
		for _, m := range members {
			ch.Members = append(ch.Members, m.AgentID)
		}
		o.Channels = append(o.Channels, ch)
	}
	var tasks []struct {
		ID, Channel, Owner, Parent, Instruction, Expected, State, Error, Deps string
		Created, Updated                                                      string
		Messages, Tokens                                                      int
		Cost                                                                  float64
	}
	err = w.query(path, `with m as (
			select json_extract(message_json,'$.taskId') as task,
				min(json_extract(message_json,'$.message.createdAt')) as created,
				max(json_extract(message_json,'$.message.createdAt')) as updated,
				count(*) as n,
				sum(coalesce(json_extract(message_json,'$.message.trace.tokens'),0)) as tokens,
				sum(coalesce(json_extract(message_json,'$.message.trace.costUsd'),0)) as cost
			from projection_channel_messages
			where json_extract(message_json,'$.taskId') is not null and coalesce(json_extract(message_json,'$.superseded'),0) = 0
			group by 1)
		select t.task_id as ID, t.channel_id as Channel,
			coalesce(json_extract(t.task_json,'$.ownerAgentId'),'') as Owner,
			coalesce(json_extract(t.task_json,'$.parentTaskId'),'') as Parent,
			coalesce(json_extract(t.task_json,'$.instruction'),'') as Instruction,
			coalesce(json_extract(t.task_json,'$.expectedResult'),'') as Expected,
			coalesce(json_extract(t.task_json,'$.state'),'') as State,
			coalesce(json_extract(t.task_json,'$.error.message'),json_extract(t.task_json,'$.error'),'') as Error,
			coalesce(json_extract(t.task_json,'$.dependencies'),'[]') as Deps,
			coalesce(m.created,'') as Created, coalesce(m.updated,'') as Updated,
			coalesce(m.n,0) as Messages, coalesce(m.tokens,0) as Tokens, coalesce(m.cost,0) as Cost
		from projection_channel_tasks t left join m on m.task = t.task_id`, &tasks)
	if err != nil {
		o.Err = firstLine(err.Error())
		return o
	}
	for _, t := range tasks {
		ot := &obTask{ID: t.ID, Channel: t.Channel, Owner: t.Owner, Parent: t.Parent, Instruction: t.Instruction, Expected: t.Expected,
			State: t.State, Error: t.Error, Messages: t.Messages, Tokens: t.Tokens, CostUSD: t.Cost}
		ot.Created, _ = time.Parse(time.RFC3339Nano, t.Created)
		ot.Updated, _ = time.Parse(time.RFC3339Nano, t.Updated)
		var deps []any
		json.Unmarshal([]byte(t.Deps), &deps)
		for _, d := range deps {
			switch d := d.(type) {
			case string:
				ot.Deps = append(ot.Deps, d)
			case map[string]any:
				if id, ok := d["taskId"].(string); ok {
					ot.Deps = append(ot.Deps, id)
				}
			}
		}
		o.Tasks = append(o.Tasks, ot)
	}
	return o
}

// readOpenBotMessages reads a task's thread, oldest first.
func readOpenBotMessages(w *watcher, path, task string) ([]obMessage, error) {
	var rows []struct {
		Author, Kind, At, Text string
	}
	q := `select coalesce(json_extract(message_json,'$.author.name'),'') as Author,
			coalesce(json_extract(message_json,'$.author.kind'),'') as Kind,
			coalesce(json_extract(message_json,'$.message.createdAt'),'') as At,
			coalesce(json_extract(message_json,'$.message.text'),'') as Text
		from projection_channel_messages
		where json_extract(message_json,'$.taskId') = '` + strings.ReplaceAll(task, "'", "''") + `'
			and coalesce(json_extract(message_json,'$.superseded'),0) = 0
		order by sequence`
	if err := w.query(path, q, &rows); err != nil {
		return nil, err
	}
	var out []obMessage
	for _, r := range rows {
		if strings.TrimSpace(r.Text) == "" {
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, r.At)
		out = append(out, obMessage{Author: r.Author, Agent: r.Kind == "agent", At: at, Text: r.Text})
	}
	return out, nil
}

// obStatus is the board's status of an OpenBot task's state.
func obStatus(state string) Status {
	switch state {
	case "running", "active", "in_progress":
		return Running
	case "completed", "done", "cancelled", "canceled":
		return Done
	case "failed", "interrupted", "blocked", "needs_input":
		return Review
	}
	return Todo // waiting, pending, queued
}

var mentionRe = regexp.MustCompile(`@\[([^\]]+)\]\(agent:[^)]*\)`)

// plainMentions writes OpenBot's mentions, @[Name](agent:id), as @Name.
func plainMentions(s string) string { return mentionRe.ReplaceAllString(s, "@$1") }

// obTitle is a task's title: the first line of its instruction, its
// mentions plain.
func obTitle(t *obTask) string {
	s := strings.TrimSpace(plainMentions(t.Instruction))
	if s == "" {
		return "Untitled task"
	}
	return firstLine(s)
}

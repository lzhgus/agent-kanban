<p align="center">
  <img src="assets/icon.png" width="128" height="128" alt="Agent Kanban app icon">
</p>

<h1 align="center">Agent Kanban</h1>

<p align="center">
  <b>One board for all your coding agents.</b><br>
  <a href="https://agent-kanban.lzhgus.com">Website</a> ·
  <a href="https://agent-kanban.lzhgus.com/demo/">Live demo</a> ·
  <a href="#download">Download</a> ·
  <a href="#getting-started">Getting started</a><br>
  <b>English</b> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/lzhgus/agent-kanban/releases/latest"><img src="https://img.shields.io/github/v/release/lzhgus/agent-kanban?label=download&logo=apple&color=c8f169" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lzhgus/agent-kanban?color=blue" alt="MIT License"></a>
  <a href="https://awesomemygo.dev/apps/agent-kanban"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo"></a>
</p>

<p align="center">
  <a href="https://agent-kanban.lzhgus.com">
    <img src="assets/promo-en.gif" width="760" alt="20-second demo: a new task goes from To Do to Running, gets reviewed by another agent, and lands in Done">
  </a>
  <br>
  <sub>20-second promo (mocked data). <a href="site/media/promo-en.mp4">MP4 version</a> · <a href="https://agent-kanban.lzhgus.com/demo/">interactive version</a></sub>
</p>

Agent Kanban is a desktop app that runs Claude Code, GitHub Copilot CLI,
Antigravity, Grok Build, Pi, Kimi Code and OpenCode as tasks on a kanban
board. Each task works on its own git branch. Agents can plan before they
build, review each other's work, ask you questions and file tasks for one
another, and you see every agent's progress, token usage and plan quota in
one place.

It drives the CLIs you have installed and signed in to, so it uses your
existing subscriptions: no API keys, no account, no server. Everything runs on
your machine.

> **Status: early (0.1.x).** Claude Code is used day to day. Grok Build, Pi,
> Kimi Code and OpenCode pass the end-to-end checks against their real CLIs.
> GitHub Copilot CLI and Antigravity are implemented and being tested, and
> Codex sessions are watched read-only. Expect rough edges, and please
> [open an issue](https://github.com/lzhgus/agent-kanban/issues) when
> something breaks.

## Download

**[Download the latest release](https://github.com/lzhgus/agent-kanban/releases/latest)** for macOS: a signed and
notarized universal app (Apple Silicon and Intel) for macOS 12 or newer,
about 10 MB. The current version is
[`agent-kanban-0.1.4.dmg`](https://github.com/lzhgus/agent-kanban/releases/download/v0.1.4/agent-kanban-0.1.4.dmg).

1. Open the DMG and drag **Agent Kanban** to Applications.
2. Open it from Applications, the Dock or Spotlight.

Or with [Homebrew](https://github.com/lzhgus/homebrew-tap):

```sh
brew install --cask lzhgus/tap/agent-kanban
```

You still need git and at least one of the [agent CLIs](#supported-agents)
it supports, installed and signed in. You don't need Go unless you
[build from source](#build-from-source).

## What it does

- **Tasks are conversations.** Start a task, then reply to it to ask for
  changes: the agent picks up where it stopped, in the same session.
- **Talk to it while it works.** Type into a running task: Claude Code,
  Grok Build and Pi read your message at their next step, in the same turn;
  other agents get it when their turn ends.
- **A branch per task.** In a git repository, every task works in its own
  worktree on a `kanban/<id>-<title>` branch, so agents never touch your
  checkout or each other's files. Each turn ends in a commit, the Changes tab
  shows the diff, and **Merge** brings it into your branch when you are ready.
  Hover a change in the diff and click **Revert** to take just that change
  off the branch.
- **Ready to run.** A new worktree gets the ignored files git leaves
  behind: your `.env` files, or what a `.worktreeinclude` at the top of your
  repository names (gitignore patterns, `node_modules/` included). Then
  `.agent-kanban/setup.sh` runs in it, if your checkout has one, with
  `AGENT_KANBAN_SOURCE` set to your checkout.
- **Pull requests.** **Open PR** pushes the task's branch and opens a pull
  request with the GitHub CLI (`gh`), described with what you asked and what
  the agent did; after more turns, **Update PR** pushes again. The two
  buttons by the folder open the task's worktree in your editor or terminal.
- **Plan first.** A task can start with a read-only planning turn. The plan
  waits for you to confirm or revise it before any code changes.
- **AI review.** At a plan or at finished changes, have another agent review.
  The task's agent revises, and the loop runs until the reviewer approves or
  the rounds you chose run out. The decision stays yours.
- **Agents work together.** A built-in MCP server lets an agent hand part
  of its task to another agent as a subtask, on a branch of its own branch
  and with no plan to confirm, then wait for it (`wait_todo`), message it
  while it works or ask it for more (`message_todo`), and merge its branch.
  Tick **Lead** on a new task to have its agent split the work this way.
  Agents can also ask you a question (`ask_user`), file follow-up tasks
  (`create_todo`), show what they are doing on their card (`report_status`),
  and read the board (`list_todos`, `get_todo`).
- **It tells you when it needs you.** A task that stops at a plan, a
  question, finished work or an error is marked until you open it. The Dock
  badge and the menu bar icon count them, a notification names each while
  the app is in the background, and ⌘J opens the next. The menu bar icon's
  menu opens any of them, or a new task.
- **Schedules.** Set **Repeat** on a new task (every hour, every day,
  weekdays or every week, at a time you choose) and it runs on that
  timetable, each run a new task on its own branch. A run missed while the
  app was closed happens once when it opens.
- **Survives a restart.** Quit the app in the middle of a turn, and when it
  opens again the agent resumes its conversation where it was.
- **Undo a turn.** Took a wrong turn? **Undo turn** puts the task's branch
  back as it was before the last turn and takes that turn out of Claude
  Code's conversation. What the agent did outside the worktree stays.
- **Use the board from your terminal.** Click **Use from your terminal** to
  copy a `claude mcp add` command: then Claude Code in any terminal can file
  tasks on the board, wait for them and message them.
- **Take over a terminal session.** Open a Claude Code session the board is
  watching and click **Continue on the board**: your replies resume it, in
  its folder.
- **Usage at a glance.** Tokens and cost per task and per agent, and each
  agent's plan windows (Claude's 5-hour and weekly limits, Copilot's premium
  requests, and so on) with when they reset.
- **Queue.** Choose how many agents run at once; the rest wait their turn.
- **Auto pickup.** Double-click the To Do column to jot down a task for an
  agent, or for **any** agent. Turn on **Auto** and free agents take To Do
  tasks first come, first served, one at a time each; a task for any agent
  goes to the free one with the most quota left. Tasks an agent filed
  always plan first and wait for you to confirm.
- **Sessions outside the board.** Claude Code, Codex, Antigravity and Grok
  Build sessions you run in a terminal show up on the board too, read-only,
  with what they are doing and their token usage where the agent records it.

- **Project boards.** Besides the home board, create a board per project,
  in the manner of Trello: lists of your own beside lists that follow a
  status (cards move there as their agent works), drag cards and lists,
  search and filter by member, label and due date. A card has a cover,
  labels, members, a due date, a description, checklists and comments, on
  a back that opens over the board; **Agent details** opens its run.
- **OpenBot.** With OpenBot installed, a board's
  members are OpenBot agents, and a board linked to one of its channels
  shows the channel's tasks, with their thread, beside its own cards. The
  board reads OpenBot's database read-only: tasks are filed in OpenBot.

## Supported agents

| Agent | Run tasks | Board tools (MCP) | Quota |
|---|---|---|---|
| [Claude Code](https://docs.anthropic.com/en/docs/claude-code) | ✅ | ✅ | ✅ |
| [GitHub Copilot CLI](https://github.com/github/copilot-cli) | 🧪 | 🧪 | 🧪 |
| Antigravity CLI (`agy`) | 🧪 | — | 🧪 |
| Grok Build (`grok`) | ✅ | ✅ | ✅ |
| [Pi](https://pi.dev) (`pi`) | ✅ | ✅ | — |
| Kimi Code (`kimi`) | ✅ | ✅ | — |
| [OpenCode](https://opencode.ai) (`opencode`) | ✅ | ✅ | — |
| [Codex](https://github.com/openai/codex) | watched read-only | — | ✅ |

✅ tested · 🧪 implemented, being tested

Grok Build, Pi, Kimi Code and OpenCode run with config of the board's own:
they share your sign-in, providers and default model, but not your rules,
hooks, plugins, extensions or MCP servers. Their tokens are counted per task;
only Grok Build has a plan quota to show.

## How it compares

The closest project we know of is [Vibe Kanban](https://github.com/BloopAI/vibe-kanban).
Both put coding agents on a kanban board with a git branch per task. The
differences below come from Vibe Kanban's own README and docs as of
2026-11-13, not from hands-on testing; corrections are welcome.

| | Agent Kanban | Vibe Kanban |
|---|---|---|
| License | MIT | Apache-2.0 |
| How you run it | Native macOS app (signed DMG) | `npx vibe-kanban` from a terminal |
| Agents | Claude Code, Grok Build, Pi, Kimi Code, OpenCode; Copilot CLI and Antigravity in testing; Codex watched read-only | Claude Code, Codex, Gemini CLI, GitHub Copilot, Amp, Cursor, OpenCode, Droid, CCR, Qwen Code |
| Per task | A git worktree and `kanban/<id>-<title>` branch | A workspace with a branch, a terminal and a dev server |
| Review | Another agent reviews a plan or changes, in a loop, then merge or open a pull request | Diff review with inline comments, then a pull request |
| Agents working together | Subtasks, messages and questions through a built-in MCP server | — |
| Usage | Tokens per task and each agent's plan quota | — |
| Extras | Schedules, undo a turn, terminal sessions shown read-only, `.env` files and a setup script in each worktree | Built-in browser preview with devtools; PRs with generated descriptions |
| Project status | Early, 0.1.x | Its README says the project is sunsetting |

"—" means we did not find it in their docs, not that it is missing.

## Getting started

[Download](#download) and open the app, then click **New task**, describe
what to do, pick an agent and a folder, and press **Add & Run**. Tick
**Plan first** to review a plan before the agent changes anything.

Opened from Finder, it reads your login shell's `PATH` to find the agent
CLIs.

### Build from source

Prefer to run it from source? You need macOS or Linux, [Go](https://go.dev/dl/)
1.27.3 or newer, git, and at least one of the agent CLIs above, installed
and signed in.

```sh
git clone https://github.com/lzhgus/agent-kanban.git
cd agent-kanban
go run .
```

### Build the app

To build your own app bundle instead of using the release DMG:

```sh
go run github.com/egoist/mygo/cmd/mygo build -skip-dmg
cp -R "build/darwin-arm64/Agent Kanban.app" /Applications/
```

The app icon is `assets/icon.png` (set as `icon` in `mygo.json`); replace that
file, or point `icon` at `assets/icon-alt-cream.png`, and rebuild to swap it.

The app and `go run .` share the same board.

### Linux

`go run .` and `go build .` work on Linux too. They need GTK 3 (and
`libayatana-appindicator3` for the tray icon). **Open in** uses the first of
Cursor, VS Code, VSCodium, Zed and Windsurf on your PATH, and a terminal such as
Ghostty, kitty, Alacritty, Konsole or GNOME Terminal.

To build and install it as a Flatpak for your user (needs `flatpak-builder`;
it fetches `org.gnome.Sdk//51` from Flathub if missing):

```sh
packaging/flatpak/build.sh
flatpak run io.github.lzhgus.AgentKanban
```

`packaging/flatpak/build.sh --bundle agent-kanban.flatpak` writes a
single-file bundle instead, as CI does for every pull request and release
(`.github/workflows/linux.yml`); install one with
`flatpak install --user agent-kanban.flatpak`.

The agents' CLIs, git and gh stay on your system: the Flatpak runs them on
the host through `flatpak-spawn --host`, with your login shell's PATH, and
shares the board with `go run .`.

Windows is not supported yet.

## How a task flows

```
To Do ─▶ Running ─▶ Review ─▶ Done
To Do ─▶ Running (plan) ─▶ Confirm ─▶ Running ─▶ Review ─▶ Done    with Plan first
```

- **To Do**: filed, not started (or waiting for a free agent, with Auto on).
- **Running**: an agent is working (or **Queued**, waiting for a free slot).
- **Confirm**: a plan, or an agent's question, waits for you.
- **Review**: the turn is done; reply, review, merge, or hand it off.
- **Done**: finished. Agents' sessions you run outside the board move here
  after two idle hours.

## Good to know

- **Agents run unattended.** Each agent runs headless with its permission
  prompts turned off, inside the task's worktree (or the folder itself when
  it is not a git repository). Only point it at code you trust them with.
- **Planning and reviewing are read-only.** Whatever a planning or review turn
  leaves behind is reset when it ends.
- **The MCP server is local.** It listens on `127.0.0.1` only, and each turn
  gets its own URL that stops working when the turn ends.
- **Where things live.** The board is saved in
  `~/Library/Application Support/agent-kanban/board.json`, worktrees next to
  it in `worktrees/`. Deleting a task removes its worktree but keeps its
  branch in your repository.

## Development

```sh
go test ./...
go vet ./...
```

End-to-end checks against the real Claude Code CLI (they use a little of
your plan; `EVAL_MODEL` picks the model, haiku by default):

```sh
go test -tags eval -run TestEval -v -timeout 20m
```

Built with [MyGo](https://github.com/egoist/mygo), which draws the native UI
in pure Go.

## Website

The landing page at [agent-kanban.lzhgus.com](https://agent-kanban.lzhgus.com)
lives in [`site/`](site): plain HTML, CSS and a few lines of JS. The English
and Chinese pages are generated from one template:

```sh
python3 scripts/build-site.py   # writes site/index.html and site/zh/index.html
```

It is served as-is by Cloudflare Pages; there is no build step.

## License

[MIT](LICENSE)

/*
Copyright © 2026 Shinnosuke Sawada-Dazai <3600530+Warashi@users.noreply.github.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tui

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// entry is one clone in the output of chelly handoff list --json.
type entry struct {
	Repo   string `json:"repo"`
	Owner  string `json:"owner"`
	Name   string `json:"name"`
	Clone  string `json:"clone"`
	State  string `json:"state"`
	Head   string `json:"head"`
	Branch string `json:"branch"`
}

const (
	handoffCommand = "handoff"
	runCommand     = "run"
	repoFlag       = "--repo"
	handoffFlag    = "--handoff"
)

const help = "f fetch  l log  t take  u update  s send  x rm  r run  /filter  tab view  q quit"

type listedMsg struct {
	entries []entry
	err     error
}

type agentMsg struct {
	env []string
	err error
}

// agentCmd starts the agent before the first list, which would otherwise
// start one of its own.
func (m Model) agentCmd() tea.Cmd {
	start := m.opts.StartAgent

	return func() tea.Msg {
		if start == nil {
			return agentMsg{env: nil, err: nil}
		}

		env, err := start()

		return agentMsg{env: env, err: err}
	}
}

// listCmd reads handoff list --all --json.
func (m Model) listCmd() tea.Cmd {
	chelly, env := m.opts.Chelly, m.agentEnv

	return func() tea.Msg {
		var entries []entry
		if err := outputJSON(&entries, "", env, chelly, handoffCommand, "list", "--all", "--json"); err != nil {
			return listedMsg{entries: nil, err: err}
		}

		return listedMsg{entries: entries, err: nil}
	}
}

func (m Model) cloneRows() []row {
	rows := make([]row, 0, len(m.entries))

	for _, entry := range m.entries {
		current := row{
			key:   entry.Clone,
			cells: []string{entry.Repo, entry.Name, entry.State, short(entry.Head), entry.Branch},
			// The clone is in a volume only containers see, so a session on it
			// is that of its name.
			name: entry.Name, owners: nil, target: nil, runDir: "", runArgs: []string{handoffFlag, entry.Name},
		}

		if entry.Owner != "" {
			current.owners = []string{entry.Owner}
			current.target = []string{repoFlag, entry.Owner, entry.Name}
		}

		rows = append(rows, current)
	}

	return rows
}

func (m Model) nameRows() []row {
	var names []string

	for _, entry := range m.entries {
		if !slices.Contains(names, entry.Name) {
			names = append(names, entry.Name)
		}
	}

	slices.Sort(names)

	rows := make([]row, 0, len(names))

	for _, name := range names {
		var repos, states, owners []string

		for _, entry := range m.entries {
			if entry.Name != name {
				continue
			}

			repos = append(repos, entry.Repo)

			if !slices.Contains(states, entry.State) {
				states = append(states, entry.State)
			}

			if entry.Owner != "" {
				owners = append(owners, entry.Owner)
			}
		}

		current := row{
			key: name, cells: []string{name, strings.Join(states, ","), strings.Join(repos, " ")},
			name: name, owners: owners, target: nil, runDir: "", runArgs: []string{handoffFlag, name},
		}

		// The repositories shown, not --every-repo, which would look them
		// up again with an agent and could find others than those asked about.
		for _, owner := range owners {
			current.target = append(current.target, repoFlag, owner)
		}

		if current.target != nil {
			current.target = append(current.target, name)
		}

		rows = append(rows, current)
	}

	return rows
}

func short(head string) string {
	return head[:min(len(head), shortHead)]
}

// rowKeys work on the clones of the selected row. Whether an operation
// applies to their state is not checked here: chelly refuses what does
// not apply, and its message stays on the terminal.
var rowKeys = map[string]func(Model, row) (Model, tea.Cmd){
	"f": handoffOp("fetch", func(selected row) script {
		return regardless(run("fetch", selected), logThenTake(selected))
	}),
	"l": handoffOp("log", logThenTake),
	"t": handoffOp("take", take),
	"u": handoffOp("update", func(selected row) script { return run("update", selected) }),
	"s": handoffOp("send", func(selected row) script { return run("send", selected) }),
	"x": handoffOp("remove", remove),
	//nolint:unparam // the signature of every row key
	"r": func(model Model, selected row) (Model, tea.Cmd) {
		model.menu = &menu{title: runCommand + " " + selected.name, options: model.runOptions(), actions: []menuAction{{
			key: "r", label: runCommand,
			run: func(m Model, flags []string) (Model, tea.Cmd) {
				return m, m.terminal(runCommand+" "+selected.name, func(term *session) error {
					return term.chelly(selected.runDir, slices.Concat([]string{runCommand}, flags, selected.runArgs)...)
				})
			},
		}}}

		return model, nil
	},
}

func handoffOp(verb string, operation func(row) script) func(Model, row) (Model, tea.Cmd) {
	return func(model Model, selected row) (Model, tea.Cmd) {
		if selected.target == nil {
			model.status = "no repository records " + selected.name

			return model, nil
		}

		return model, model.terminal(verb+" "+selected.name, operation(selected))
	}
}

func run(verb string, selected row) script {
	return func(term *session) error {
		return term.chelly("", append([]string{handoffCommand, verb}, selected.target...)...)
	}
}

// regardless runs next even when first fails: fetch and log fail for one
// clone without commits among the clones of a name, while take of the
// others still applies, and take refuses what does not.
func regardless(first, next script) script {
	return func(term *session) error {
		return errors.Join(first(term), next(term))
	}
}

// logThenTake shows the fetched commits with their patches and offers to
// take them. log flags go before the name; the rest belongs to git log.
func logThenTake(selected row) script {
	return regardless(func(term *session) error {
		return term.chelly("", append(append([]string{handoffCommand, "log"}, selected.target...), "-p")...)
	}, take(selected))
}

func take(selected row) script {
	onto := make([]string, 0, len(selected.owners))
	for _, owner := range selected.owners {
		onto = append(onto, currentBranch(owner)+" of "+owner)
	}

	question := "take " + selected.name + " onto " + strings.Join(onto, ", ") +
		"? [y/N, f: --force including commits that failed the check, w: into new worktrees, W: w with --force]"

	return func(term *session) error {
		var force []string

		switch term.ask(question) {
		case "y":
		case "f":
			force = []string{"--force"}
		case "w":
			return term.takeIntoWits(selected, nil)
		case "W":
			return term.takeIntoWits(selected, []string{"--force"})
		default:
			return errDeclined
		}

		return term.chelly("", slices.Concat([]string{handoffCommand, "take"}, selected.target, force)...)
	}
}

// takeIntoWits takes the commits into a new worktree of each repository,
// named after the handoff, and offers to push each and create a pull
// request. A repository that fails is left out and the others go on.
func (s *session) takeIntoWits(selected row, force []string) error {
	var (
		errs []error
		wits []string
	)

	for _, owner := range selected.owners {
		path, err := s.addWit(owner, selected.name)
		if err == nil {
			err = s.chelly("", slices.Concat([]string{handoffCommand, "take", repoFlag, path, selected.name}, force)...)
		}

		if err != nil {
			errs = append(errs, err)

			continue
		}

		wits = append(wits, path)
	}

	for _, path := range wits {
		if s.ask("push "+path+" and create a pull request? [y/N]") == "y" {
			errs = append(errs, s.pullRequest(path, selected.name))
		}
	}

	return errors.Join(errs...)
}

func remove(selected row) script {
	return ask("remove "+selected.name+" from "+strings.Join(selected.owners, ", "),
		"discarding uncollected work", "remove", selected)
}

// ask runs the operation on y, and with --force on f.
func ask(question, force, verb string, selected row) script {
	return func(term *session) error {
		args := append([]string{handoffCommand, verb}, selected.target...)

		switch term.ask(question + "? [y/N, f: --force, " + force + "]") {
		case "y":
		case "f":
			args = append(args, "--force")
		default:
			return errDeclined
		}

		return term.chelly("", args...)
	}
}

// currentBranch names what take would commit onto.
func currentBranch(dir string) string {
	out, err := exec.CommandContext(context.Background(), "git", "-C", dir, //nolint:gosec // the owner's repository
		"symbolic-ref", "--quiet", "--short", "HEAD").Output()
	if err != nil {
		return "a detached HEAD"
	}

	return strings.TrimSpace(string(out))
}

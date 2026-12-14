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
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// wit is one worktree in the output of git-wit ls --json.
type wit struct {
	ID     string  `json:"id"`
	Path   string  `json:"path"`
	Memo   string  `json:"memo"`
	Branch *string `json:"branch"`
	Head   *string `json:"head"`
}

type witsMsg struct {
	repo string
	wits []wit
	err  error
}

const witHelp = "a add  x rm  P push and pull request  /filter  tab back  q quit"

var errNoWitPath = errors.New("git-wit add printed no path")

// openWits shows the worktrees of the selected repository.
func openWits(m Model, selected row) (Model, tea.Cmd) {
	m.view, m.witRepo, m.wits, m.selected = viewWits, selected.key, nil, ""

	return m, m.witsCmd()
}

func (m Model) witsCmd() tea.Cmd {
	repo, gitWit := m.witRepo, m.opts.GitWit

	return func() tea.Msg {
		var wits []wit

		err := outputJSON(&wits, repo, nil, gitWit, "ls", "--json")

		return witsMsg{repo: repo, wits: wits, err: err}
	}
}

// listedWits shows the worktrees unless another repository has been opened
// since they were asked for.
func (m Model) listedWits(msg witsMsg) Model {
	if msg.repo != m.witRepo {
		return m
	}

	m.wits = append([]wit{}, msg.wits...)
	if msg.err != nil {
		m.status = "listing the worktrees failed: " + msg.err.Error()
	}

	return m
}

func (m Model) witRows() []row {
	rows := make([]row, 0, len(m.wits))

	for _, w := range m.wits {
		rows = append(rows, row{
			key: w.ID, cells: []string{w.Memo, orDash(w.Branch), orDash(w.Head), w.Path},
			name: w.Memo, owners: []string{m.witRepo}, target: nil, runDir: w.Path, runArgs: nil,
		})
	}

	return rows
}

func orDash(value *string) string {
	if value == nil {
		return "-"
	}

	return *value
}

// witKeys work on the selected worktree.
var witKeys = map[string]func(Model, row) (Model, tea.Cmd){
	"x": func(m Model, selected row) (Model, tea.Cmd) {
		repo, gitWit := m.witRepo, m.opts.GitWit

		return m, m.terminal("git-wit rm "+selected.name, func(term *session) error {
			args := []string{"rm", selected.key}

			switch term.ask("remove the worktree " + selected.name + " at " + selected.runDir +
				"? [y/N, f: --force, discarding untracked files]") {
			case "y":
			case "f":
				args = append(args, "--force")
			default:
				return errDeclined
			}

			return term.run(repo, nil, gitWit, args...)
		})
	},
	"P": func(m Model, selected row) (Model, tea.Cmd) {
		return m, m.terminal("pull request from "+selected.name, func(term *session) error {
			return term.pullRequest(selected.runDir, "")
		})
	},
}

// addWit asks for a memo and makes a worktree with it.
func (m Model) addWit() tea.Cmd {
	repo := m.witRepo

	return m.terminal("git-wit add", func(term *session) error {
		memo := term.ask("memo of the worktree:")
		if memo == "" {
			return errDeclined
		}

		_, err := term.addWit(repo, memo)

		return err
	})
}

// addWit makes a worktree of repo and returns its path, which git-wit
// prints last, after the output of its hooks.
func (s *session) addWit(repo, memo string) (string, error) {
	var stdout bytes.Buffer

	cmd := s.command(repo, nil, s.opts.GitWit, "add", memo)
	cmd.Stdout = io.MultiWriter(s.out, &stdout)

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git-wit add: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")

	_, path, ok := strings.Cut(lines[len(lines)-1], "\t")
	if !ok || path == "" {
		return "", errNoWitPath
	}

	return path, nil
}

// pullRequest pushes the branch of the worktree in dir and creates a pull
// request from it with gh on the terminal. A detached HEAD gets a branch
// first, named suggested unless another name is typed.
func (s *session) pullRequest(dir, suggested string) error {
	branch, err := output(dir, nil, s.opts.Git, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || len(bytes.TrimSpace(branch)) == 0 {
		name := s.ask("branch to create [" + suggested + "]:")
		if name == "" {
			name = suggested
		}

		if name == "" {
			return errDeclined
		}

		if err := s.run(dir, nil, s.opts.Git, "switch", "-c", name); err != nil {
			return err
		}

		branch = []byte(name)
	}

	if err := s.run(dir, nil, s.opts.Git, "push", "-u", "origin", string(bytes.TrimSpace(branch))); err != nil {
		return err
	}

	return s.run(dir, nil, s.opts.GH, "pr", "create")
}

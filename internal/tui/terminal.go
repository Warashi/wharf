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
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type finishedMsg struct {
	status string
}

// errDeclined ends a script whose question was not answered yes.
var errDeclined = errors.New("cancelled")

// script is an operation on the terminal: chelly commands and the questions
// between them, so that a sequence needs no state on the screen.
type script func(*session) error

// session is the terminal a script runs on.
type session struct {
	opts Options
	// agentEnv goes to the chelly handoff commands only: a session started
	// with chelly run must not see the agent.
	agentEnv []string
	in       io.Reader
	line     *bufio.Reader
	out      io.Writer
	err      io.Writer
}

// chelly runs chelly in dir, or where the screen started when dir is empty.
func (s *session) chelly(dir string, args ...string) error {
	var env []string
	if len(args) > 0 && args[0] == handoffCommand {
		env = s.agentEnv
	}

	return s.run(dir, env, s.opts.Chelly, args...)
}

// run runs program in dir with env added to the environment.
func (s *session) run(dir string, env []string, program string, args ...string) error {
	return s.command(dir, env, program, args...).Run() //nolint:wrapcheck // shown as the result of the script
}

// command shows program and its arguments and returns it to run in dir on
// the terminal.
func (s *session) command(dir string, env []string, program string, args ...string) *exec.Cmd {
	_, _ = fmt.Fprintf(s.out, "$ %s %s\n", filepath.Base(program), strings.Join(args, " "))

	cmd := exec.CommandContext(context.Background(), program, args...) //nolint:gosec // the programs of Options
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, s.out, s.err

	cmd.Env = append(os.Environ(), env...)

	// Any other reader would be copied into a pipe in the background,
	// taking the answers to the questions that follow.
	if file, ok := s.in.(*os.File); ok {
		cmd.Stdin = file
	}

	return cmd
}

// ask prints a question and returns the answer.
func (s *session) ask(question string) string {
	_, _ = fmt.Fprint(s.out, question+" ")
	answer, _ := s.line.ReadString('\n')

	return strings.TrimSpace(answer)
}

// terminal hands the terminal to a script and reports how it ended. Output
// is gone once the screen returns, so it waits for Enter unless the script
// was declined, which the user has just seen.
func (m Model) terminal(title string, run script) tea.Cmd {
	command := &terminalCommand{
		opts: m.opts, agentEnv: m.agentEnv, run: run, in: nil, out: io.Discard, err: io.Discard,
	}

	return m.opts.Exec(command, func(err error) tea.Msg {
		switch {
		case errors.Is(err, errDeclined):
			return finishedMsg{status: title + ": cancelled"}
		case err != nil:
			return finishedMsg{status: title + ": " + err.Error()}
		default:
			return finishedMsg{status: title + ": done"}
		}
	})
}

type terminalCommand struct {
	opts     Options
	agentEnv []string
	run      script
	in       io.Reader
	out      io.Writer
	err      io.Writer
}

func (c *terminalCommand) SetStdin(r io.Reader)  { c.in = r }
func (c *terminalCommand) SetStdout(w io.Writer) { c.out = w }
func (c *terminalCommand) SetStderr(w io.Writer) { c.err = w }

func (c *terminalCommand) Run() error {
	terminal := &session{
		opts: c.opts, agentEnv: c.agentEnv, in: c.in, line: bufio.NewReader(c.in), out: c.out, err: c.err,
	}

	err := c.run(terminal)
	if errors.Is(err, errDeclined) {
		return err
	}

	state := "done"
	if err != nil {
		state = err.Error()
	}

	terminal.ask("\n[" + state + "] press Enter to return")

	return err
}

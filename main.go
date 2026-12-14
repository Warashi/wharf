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

// Command wharf is a full-screen view of the repositories under ghq, their
// git-wit worktrees, and their chelly handoffs.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Warashi/wharf/internal/agent"
	"github.com/Warashi/wharf/internal/tui"
	"golang.org/x/term"
)

var errNoTerminal = errors.New("wharf needs a terminal on stdin and stdout")

const chelly = "chelly"

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "wharf:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errNoTerminal
	}

	stopAgent := func() {}
	defer func() { stopAgent() }()

	//nolint:wrapcheck // Run says what failed
	return tui.Run(ctx, tui.Options{
		Chelly: chelly, GH: "gh", Ghq: "ghq", GitWit: "git-wit", Git: "git", Repo: startRepo(ctx),
		Profiles: configNames(ctx, "profiles"), Workspaces: configNames(ctx, "workspaces"), Exec: nil,
		StartAgent: func() ([]string, error) {
			env, stop, err := agent.Start(ctx, chelly)
			if err == nil {
				stopAgent = stop
			}

			return env, err
		},
	})
}

// configNames returns the names of the profiles or workspaces of chelly;
// none when chelly cannot tell, so that a session starts with the defaults.
func configNames(ctx context.Context, key string) []string {
	out, err := exec.CommandContext(ctx, chelly, "config", "get", key).Output() //nolint:gosec // the keys above
	if err != nil {
		return nil
	}

	return names(string(out))
}

// names splits the output of chelly config get. The default profile is
// what a session starts with when none is chosen, so it is left out.
func names(out string) []string {
	var names []string

	for name := range strings.SplitSeq(strings.TrimSpace(out), ",") {
		if name != "" && name != "default" {
			names = append(names, name)
		}
	}

	return names
}

// startRepo returns the repository the screen starts in, or "" outside one.
func startRepo(ctx context.Context) string {
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

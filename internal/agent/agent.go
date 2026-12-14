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

// Package agent keeps one chelly handoff agent container for the handoff
// commands wharf runs, with chelly handoff agent.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var errNoEnvironment = errors.New("chelly handoff agent printed no environment")

// Start runs chelly handoff agent and returns the environment that has
// handoff commands use its container, with what ends it. The agent also
// ends when wharf exits, since its stdin closes then.
func Start(ctx context.Context, chelly string) ([]string, func(), error) {
	// Not bound to ctx: closing stdin, not a cancel, ends it.
	cmd := exec.CommandContext(context.WithoutCancel(ctx), chelly, "handoff", "agent")

	// The pre_run commands write to stderr, which must stay off the screen.
	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("connecting chelly handoff agent: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("connecting chelly handoff agent: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("starting chelly handoff agent: %w", err)
	}

	stop := func() {
		_ = stdin.Close()

		go func() { _ = cmd.Wait() }()
	}

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if line = strings.TrimSpace(line); err != nil || !strings.Contains(line, "=") {
		stop()

		return nil, nil, fmt.Errorf("%w: %s", errNoEnvironment, strings.TrimSpace(stderr.String()))
	}

	return []string{line}, stop, nil
}

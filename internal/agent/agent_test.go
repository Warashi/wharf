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

package agent_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Warashi/wharf/internal/agent"
)

func fakeChelly(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "chelly")
	//nolint:gosec // an executable on purpose
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o700); err != nil {
		t.Fatal(err)
	}

	return path
}

// The tests write executables, which a parallel fork can keep open for
// writing and fail their exec with ETXTBSY.

//nolint:paralleltest // see above
func TestStartReturnsTheEnvironmentAndStopEndsTheAgent(t *testing.T) {
	ended := filepath.Join(t.TempDir(), "ended")
	chelly := fakeChelly(t, `[ "$*" = "handoff agent" ] || exit 2
echo pre_run >&2
echo CHELLY_HANDOFF_AGENT_CONTAINER=shared
cat >/dev/null
echo "$*" > `+ended+"\n")

	env, stop, err := agent.Start(t.Context(), chelly)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	if len(env) != 1 || env[0] != "CHELLY_HANDOFF_AGENT_CONTAINER=shared" {
		t.Errorf("env = %q, want the container of the agent", env)
	}

	if _, err := os.Stat(ended); err == nil {
		t.Fatal("the agent ended before stop")
	}

	stop()

	for range 100 {
		out, err := os.ReadFile(ended) //nolint:gosec // a file of the test
		if err == nil && strings.TrimSpace(string(out)) == "handoff agent" {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Error("the agent did not end after stop")
}

//nolint:paralleltest // see above
func TestStartFailsWithWhatTheAgentWrote(t *testing.T) {
	_, _, err := agent.Start(t.Context(), fakeChelly(t, "echo image not found >&2\nexit 1\n"))
	if err == nil || !strings.Contains(err.Error(), "image not found") {
		t.Errorf("Start error = %v, want what the agent wrote", err)
	}
}

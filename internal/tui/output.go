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
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// output runs program in dir without a terminal and returns its stdout.
// stderr goes into the error only: hooks and warnings written there would
// break what stdout holds.
func output(dir string, env []string, program string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(context.Background(), program, args...) //nolint:gosec // the programs of Options
	cmd.Dir = dir

	cmd.Env = append(os.Environ(), env...)

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s %s: %w: %s", filepath.Base(program), strings.Join(args, " "), err,
			strings.TrimSpace(stderr.String()))
	}

	return stdout.Bytes(), nil
}

// outputJSON decodes the stdout of program into result.
func outputJSON(result any, dir string, env []string, program string, args ...string) error {
	out, err := output(dir, env, program, args...)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(out, result); err != nil {
		return fmt.Errorf("parsing %s %s: %w", filepath.Base(program), strings.Join(args, " "), err)
	}

	return nil
}

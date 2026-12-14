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

// Package tui is the full-screen view of wharf. It runs ghq, git-wit,
// chelly, git, and gh for every operation, so it adds no behavior of its own.
package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// Options configures the screen.
type Options struct{}

// Run shows the screen until the user quits.
func Run(ctx context.Context, opts Options) error {
	program := tea.NewProgram(New(opts), tea.WithContext(ctx))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("running the screen: %w", err)
	}

	return nil
}

// Model is the state of the screen.
type Model struct {
	opts Options
}

// New returns the screen.
func New(opts Options) Model {
	return Model{opts: opts}
}

// Init starts nothing yet.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles one message.
//
//nolint:ireturn // bubbletea requires tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

// View draws the screen.
func (m Model) View() tea.View {
	view := tea.NewView("wharf\n\nq quit")
	view.AltScreen = true

	return view
}

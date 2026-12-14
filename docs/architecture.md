# Architecture

## Overview

`main.go` checks the terminal and starts the screen; the screen lives in `internal/tui`. wharf keeps no state of its own: what it shows is read from ghq, chelly, git-wit, and gh, and what it does is a command of theirs.

## Package structure

| Package        | Responsibility                                                              |
|----------------|-----------------------------------------------------------------------------|
| `internal/tui` | The full-screen view, which runs ghq, git-wit, chelly, git, and gh for each operation |
| `internal/agent` | Holding `chelly handoff agent` while wharf runs; its stdin is a pipe from wharf, so it ends however wharf exits |

## The screen

The files of `internal/tui` are split by what they show or run, so that a view and its keys can be read or removed together:

| File          | Holds                                                                 |
|---------------|-----------------------------------------------------------------------|
| `tui.go`      | The model, the views, and the selection                               |
| `keys.go`     | The keys that move the selection                                      |
| `view.go`     | Drawing the table, the status, and the help                           |
| `filter.go`   | The filter of the rows                                                |
| `handoff.go`  | The handoff list and the keys on names and clones                     |
| `repos.go`    | The ghq list and the keys on repositories                             |
| `wits.go`     | The git-wit list, the keys on worktrees, and pushing them to a pull request |
| `picker.go`   | Choosing a pull request                                               |
| `menu.go`     | The popup choosing the profile and workspace of a session             |
| `terminal.go` | Scripts: commands and questions run on the terminal handed over       |
| `output.go`   | Commands run without a terminal whose stdout the screen reads         |

Operations are scripts on the terminal handed over with `tea.Exec`. A sequence (fetch, log, take; create, run) runs inside one script, so the screen holds no next step and no confirmation mode.

Lists are read from stdout only: hooks write to stderr, which goes into the error.

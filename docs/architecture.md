# Architecture

## Overview

`main.go` checks the terminal and starts the screen; the screen lives in `internal/tui`.

## Package structure

| Package        | Responsibility                                                              |
|----------------|-----------------------------------------------------------------------------|
| `internal/tui` | The full-screen view, which runs ghq, git-wit, chelly, git, and gh for each operation |

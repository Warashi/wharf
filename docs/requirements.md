# Requirements

## `wharf`

A full-screen view of the handoffs of `chelly handoff list --all --json` by name and by clone, and of the repositories `ghq list --full-path` prints with their handoffs; tab goes through them. Every operation runs ghq, chelly, git, or gh, so whether it applies is left to them. Fails without a terminal on stdin and stdout. `q` and `ctrl+c` quit. `ctrl+r` reads the lists again as after an operation, to show what changed elsewhere; it is not in the help, which has no room left in 80 columns.

- Operations hand the terminal over and wait for Enter afterwards, unless a question was declined. Questions and names are asked on that terminal, not on the screen
- The list of handoffs is read again after every operation. The selected row is kept by its key (the name, the clone, or the repository) and the first row is selected once it is gone
- The selected row is marked with `>` and shown in reverse video across the width. Names, branches, titles, and output are drawn without control characters and cut to the terminal width
- `/` filters the rows of every view to those with a cell containing the typed text, ignoring case, and the keys work on the rows shown; while typing, keys go into the filter, enter keeps it, and esc, then or later, clears it

### Handoffs

Before the first list, wharf starts `chelly handoff agent` and gives its container to every `chelly handoff` command it runs, not to `chelly run`; the agent ends with wharf. When it fails to start, the reason is shown and each command starts its own; a list that fails with it is read again without it, and the commands after that start their own.


On names and clones, with `--repo` for each repository shown:

- `f` fetches, shows `log -p`, and offers to `take`, going on when a repository fails; `l` and `t` start from log and take
- `t` and `x` (`remove`) ask first, `y` runs the operation and `f` runs it with `--force`. take names the branch and repository the commits go onto
- take can go into a new worktree instead: `w` (`W` with `--force`) runs `git-wit add NAME` in each repository and `take --repo <worktree>` there, then offers to push each worktree to a pull request as `P` on worktrees does, suggesting NAME as the branch. A repository that fails is left out
- `u` updates, `s` sends
- `r` runs `chelly run --handoff NAME` on a name or a clone, since the clones are in a volume the host does not see, with a profile and workspace chosen in a menu

### Repositories

The repositories are listed when their view is first shown, starting at the one wharf started in.

- `g` asks for a repository on the terminal and gets it with `ghq get`; the repositories are listed again after every operation
- space marks repositories; `c` creates a name, asked on the terminal, in the marked ones or else the selected one
- `p` lists the open pull requests of the selected one with `gh pr list` and creates `<repository>-pr-NUMBER` from the chosen one
- Creating can go on to run a session, unless it fails
- `w` shows the worktrees of the selected one

### Worktrees

The worktrees of one repository from `git-wit ls --json`; tab goes back to the repositories.

- `a` asks for a memo and runs `git-wit add`
- `x` asks before `git-wit rm`, `f` adds `--force`
- `P` pushes the branch of the worktree with `git push -u origin` and runs `gh pr create` on the terminal. A detached HEAD first gets a branch, asked on the terminal, with `git switch -c`

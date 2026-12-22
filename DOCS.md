# guh CLI — Command Reference

## Table of Contents

- [`guh`](#guh)
- [`account`](#account)
  - [`account save`](#account-save)
  - [`account switch`](#account-switch)
  - [`account edit`](#account-edit)
- [`branch`](#branch)
  - [`branch create`](#branch-create)
  - [`branch switch`](#branch-switch)
  - [`branch rename`](#branch-rename)
  - [`branch delete`](#branch-delete)
- [`browse`](#browse)
  - [`browse issues`](#browse-issues)
  - [`browse pr`](#browse-pr)
- [`cli`](#cli)
  - [`cli install`](#cli-install)
  - [`cli remove`](#cli-remove)
  - [`cli update`](#cli-update)
  - [`cli version`](#cli-version)
- [`clone`](#clone)
- [`commit`](#commit)
- [`diff`](#diff)
- [`init`](#init)
- [`link`](#link)
  - [`link add`](#link-add)
  - [`link remove`](#link-remove)
- [`logs`](#logs)
- [`pull`](#pull)
- [`push`](#push)
- [`signoff`](#signoff)
- [`stash`](#stash)
  - [`stash all`](#stash-all)
  - [`stash list`](#stash-list)
  - [`stash pop`](#stash-pop)
- [`undo`](#undo)

---

## `guh`

Root command. Prints a welcome message when run without a subcommand.

```
guh
> Welcome to guh! Use --help to see available commands.
```

---

## `account`

### `account save`

Save a new account with username, email, classic token, and platform.

```
guh account save <username> <email> <classicToken> <platform>
```

All four values are required and must be non-empty. `platform` is the Git provider domain (e.g. `github.com`). Credentials are stored in the user config directory under `dev.pages.codedave.guh/accounts.json`.

### `account switch`

Switch to a saved account (updates global git config and credentials).

```
guh account switch <username>
```

Sets `credential.helper` to `store`, updates `user.name` and `user.email` in global git config, and overwrites `~/.git-credentials` with the stored token. The account must have been saved with `guh account save` first.

### `account edit`

Edit accounts.json via the supported code editor

```
guh account edit
```

Opens the supported code editor; "nano", "code", "zed", "zeditor", "vi", "vim", "emacs", "notepad.exe"

---

## `branch`

No args given, lists all branches.

```
guh branch
```

Equivalent to `git branch`.

### `branch create`

Create and switch to a new branch.

```
guh branch create <name>
```

Equivalent to `git switch -c <name>`.

### `branch switch`

Switch to an existing branch.

```
guh branch switch <name>
```

Equivalent to `git switch <name>`.

### `branch rename`

Rename the current branch.

```
guh branch rename <name>
```

Equivalent to `git branch -m <name>`.

### `branch delete`

Delete the selected branch.

```
guh branch delete <branch>
```

Equivalent to `git branch -D <branch>`.

---

## `browse`

Open the repository's remote origin in the default browser.

```
guh browse
```

Equivalent to opening the repo URL (without `.git` suffix) in a browser.

### `browse issues`

Open the issues page.

```
guh browse issues
```

### `browse pr`

Open the pull requests page.

```
guh browse pr
```

Optionally, add `print` to print the URL instead of opening it.

```
guh browse issues print
guh browse pr print
guh browse print
```

---

## `cli`

### `cli install`
Installs `guh` binary to your system directly with env variable.

```
guh cli install
```

### `cli remove`
Deletes `guh` binary in your system with the env variable.

```
guh cli remove
```

> [!WARNING]
> Windows' permission issue may cause it to not delete. We have provided a command for you to delete through the terminal for you to run. We can't do anything about it because of *cough* windows

### `cli update`
Updates `guh` binary in your system.

```
guh cli update
```

> [!WARNING]
> Windows' permission issue may cause it to not update. We have provided a command for you to update through the terminal for you to run. We can't do anything about it because of *cough* windows

### `cli version`
Shows your `guh` binary hash[:7] version through git's commit.

```
guh cli version
```

---

## `clone`

Clones a github repository and spawns a nested shell inside the directory, automatically putting you in there.

```
guh clone <url>
```

---

## `commit`

Add files and commit changes. Shows `git status --short` before committing. Optionally pushes after commit and/or adds a `Signed-off-by` trailer.

```
guh commit                                                      # show edited files only
guh commit "." "message"                                        # git add . && commit
guh commit '["file1", "file2"]' "message"                       # add specific files && commit
guh commit '["file1"]' "message" "description"                  # commit with message + description
guh commit '["file1"]' "message" signoff                        # commit with signoff
guh commit '["file1"]' "message" "description" signoff          # commit with description + signoff
guh commit '["file1"]' "message" push                           # commit + push to origin
guh commit '["file1"]' "message" "description" push             # commit + push to origin
guh commit '["file1"]' "message" push signoff                   # commit + push to origin + signoff
guh commit '["file1"]' "message" push "upstream"                # commit + push to named remote
guh commit '["file1"]' "message" "description" push "all"       # commit + push to all remotes
guh commit '["file1"]' "message" push "origin" signoff          # commit + push to origin + signoff
```

**Arguments**

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | files | yes* | JSON array of files, or `"."` to add everything |
| 2 | message | yes* | Commit message |
| 3 | description | no | Optional commit description (uses `-m` twice), or `"push"`/`"signoff"` |
| 4 | push | no | Literal `"push"` to trigger a push after commit, or `"signoff"` |
| 5 | remote | no | Remote name (default `"origin"`; use `"all"` to push to all remotes), or `"signoff"` |
| 6 | signoff | no | Literal `"signoff"` to add a `Signed-off-by` trailer |

\*When no arguments are given, shows `git status --short` instead.

---

## `diff`

Show working tree changes.

```
guh diff            # show all working tree changes
guh diff <file>     # show changes for a specific file
```

Equivalent to `git diff [file]`.

---

## `init`

Initialize a new Git repository in the current directory.

```
guh init
```

Equivalent to `git init`.

---

## `link`

Show remote URLs or add/remove remotes.

```
guh link                        # show all remotes (git remote -v)
guh link add <name> <url>       # add (or replace) a remote
guh link remove <name>          # remove a remote
```

### `link add`

Set a remote URL. Removes any existing remote with the same name first, then adds it. Requires exactly 2 arguments: remote name and URL.

```
guh link add <name> <url>
```

### `link remove`

Remove a remote by name. Requires exactly 1 argument: the remote name.

```
guh link remove <name>
```

---

## `logs`

Show commit logs.

```
guh logs [commits]
```

**Arguments**

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | commits | no | Number of commits to show (default: all commits) |

Examples:

```
guh logs        # git log (full history)
guh logs 5      # git log -5 (last 5 commits)
```

---

## `pull`

Fetch and pull upstream changes.

```
guh pull
```

Runs `git fetch` followed by `git pull`.

---

## `push`

Push the current branch to a remote. Uses `-u` to set upstream tracking automatically.

```
guh push                    # git push -u origin <current-branch>
guh push <remote>           # git push -u <remote> <current-branch>
guh push all                # push to all remotes
guh push force              # git push -u --force origin <current-branch>
guh push force <remote>     # git push -u --force <remote> <current-branch>
```

When `all` is given, pushes to every remote returned by `git remote`. The first remote uses `-u` and the current branch name to set upstream tracking; subsequent remotes are pushed without the `-u` flag. Adding `force` anywhere in the arguments forces the push, overwriting the remote ref despite non-fast-forward changes.

**Arguments**

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | remote | no | Remote name, or `"all"` to push to every remote (default: `"origin"`) |

---

## `signoff`

Configure Git to sign commits with an SSH key.

```
guh signoff
```

Creates an ed25519 SSH key at `~/.ssh/id_ed25519` if one does not already exist, then configures Git with:

```
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519.pub
git config --global commit.gpgsign true
```

If `~/.ssh/id_ed25519.pub` already exists and its comment matches your Git `user.email`, key generation is skipped and the existing key is reused. The command prints the public key so you can copy it, then opens `https://github.com/settings/ssh/new` in your browser.

> [!IMPORTANT]
> Add the key to GitHub as a **Signing Key**, not an **Authentication Key**.

---

## `stash`

Stash current working directory changes.

```
guh stash
```

Equivalent to `git stash`.

### `stash all`

Stash all changes (including untracked files) with an optional name. Does not include `.gitignore`d files.

```
guh stash all
guh stash all "<name>"
```

Equivalent to `git stash push -u` or `git stash push -u -m "<name>"`.

### `stash list`

List all stashes.

```
guh stash list
```

Equivalent to `git stash list`.

### `stash pop`

Pop the latest stash, or pop a specific stash matching the given name or ref (e.g. `stash@{0}`).

```
guh stash pop
guh stash pop "<name>"
guh stash pop stash@{0}
```

When given a name, matches against the stash message in `git stash list`. Returns an error if the name is empty, matches no stash, or matches multiple stashes (listing the matching refs).

---

## `undo`

Undo local commits using `git reset`. Flavour defaults to `soft` for unrecognized values.

```
guh undo <commits> [flavour]
```

**Arguments**

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | commits | yes | Number of commits to go back (e.g. `1`) |
| 2 | flavour | no | Reset mode: `hard`, `mixed` (default: `soft`) |

Examples:

```
guh undo 1             # git reset --soft HEAD~1
guh undo 2 hard        # git reset --hard HEAD~2
guh undo 1 mixed       # git reset --mixed HEAD~1
```

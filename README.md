# project-commands (`pc`)

A cross-platform, cross-shell personal library for project-specific and global commands. Uses `fzf` for fuzzy search and inserts the selected command directly into your command line so you can review or edit it before pressing Enter.

Supports **Fish**, **Bash**, **PowerShell 7**, and **Zsh** as a single binary with zero runtime dependencies.

- Opens the project command library by default inside a Git repository (including subdirectories), and the global command library outside of one.
- Press `Ctrl-G` inside a Git repository to toggle between the project and global libraries; each new invocation resets to the default.
- Empty libraries can be opened and toggled normally; pressing `Esc` cancels without creating unnecessary files.

## Demo

![project-commands demo](assets/demo.svg)

What's shown above:
1. **Context-aware lookup**: running `pc` (or pressing `Alt-Shift-P`) inside a Git repo opens that project's command library (`Project >`) automatically.
2. **Fuzzy search & instant toggle**: filter entries with `fzf`, and press `Ctrl-G` at any time to switch between the **project** and **global** (`Global >`) libraries.
3. **Edit before running**: pressing `Enter` inserts the command directly into your prompt (e.g. `docker compose logs -f --tail=100 api`) instead of executing it immediately, so you can review or append flags (`| grep ERROR`) first.

### Example Libraries

Edit the current project's library with `pc -e` (or `pc -pe`):

```tsv
dev	pnpm run dev -- --port 3000
test	go test -race -v ./internal/...
e2e	pnpm exec playwright test --ui
migrate	docker compose exec api ./bin/migrate up
build	./scripts/build.sh v0.2.0
logs	docker compose logs -f --tail=100 api
```

Edit your global library with `pc -ge`:

```tsv
glog	git log --oneline --graph --decorate -n 20
gclean	git branch --merged | grep -v '\*\|main' | xargs -r git branch -d
ports	lsof -iTCP -sTCP:LISTEN -n -P
dps	docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'
kpods	kubectl get pods -A --sort-by=.status.startTime
```

## Prerequisites

- `git`
- `fzf` (macOS: `brew install fzf`; Debian/Ubuntu: `apt install fzf` or bundled with `bash-modern-server`; Windows: `winget install junegunn.fzf` or `scoop install fzf`)

## Install

### Homebrew (macOS / Linux)

```sh
brew install gucheen/tap/pc
```

### Scoop (Windows)

```powershell
scoop bucket add gucheen https://github.com/gucheen/scoop-bucket
scoop install pc
```

### Quick Install Script (macOS / Linux)

Downloads the latest prebuilt binary from GitHub Releases, verifies its SHA256 checksum, and installs `pc` to `~/.local/bin` (override with `PC_INSTALL_DIR` or pin a version with `PC_VERSION`):

```sh
curl -fsSL https://raw.githubusercontent.com/gucheen/project-commands/main/scripts/install.sh | sh
```

### Prebuilt Binaries (macOS / Linux / Windows)

Download the archive for your platform from [GitHub Releases](https://github.com/gucheen/project-commands/releases), extract `pc` (`pc.exe` on Windows), and place it somewhere in your `PATH`.

### Go Install

Requires Go 1.22+:

```sh
go install github.com/gucheen/project-commands/cmd/pc@latest
```

### Build from Source

```sh
go install ./cmd/pc
```

Or use the included script to cross-compile binaries for all 6 target platforms across macOS, Linux, and Windows (output goes to `dist/`):

```sh
./scripts/build.sh v0.1.0
```

## Shell Integration

### Fish (macOS / Linux)

Add to `~/.config/fish/config.fish`:

```fish
pc init fish | source
```

### Bash (Linux servers / macOS / `bash-modern-server`)

Add to `~/.bashrc` (or `~/.config/bash-modern/user/local.sh`):

```bash
eval "$(pc init bash)"
```

> In Bash, `Alt-Shift-P` and the fallback binding `Ctrl-X p` use Readline `bind -x` to insert directly into the current command line; running `pc` directly appends the selected command to history so you can press `↑` to edit and run it.

### PowerShell 7 (Windows)

Add to `$PROFILE`:

```powershell
Invoke-Expression (& pc init pwsh | Out-String)
```

> Relies on PowerShell 7's built-in `PSReadLine`. Pressing `Alt+Shift+P` or running `pc` / `pc -g` / `pc -p` inserts directly into the current command line; UTF-8 encoding is automatically enabled when reading output to prevent garbled non-ASCII characters.

### Zsh (macOS / Linux)

Add to `~/.zshrc`:

```zsh
eval "$(pc init zsh)"
```

If you don't want to register the default keybindings (keeping only the wrapper function and completions), pass `--no-bind`, e.g. `pc init bash --no-bind`.

## Usage

| Command / Keybinding | Behavior |
| --- | --- |
| `pc` / `Alt-Shift-P` (Bash/Zsh also support `Ctrl-X p`) | Open the default command library for the current directory |
| `pc -g` / `pc --global` | Open the global command library |
| `pc -p` / `pc --project` | Open the current Git project's command library (exits with error outside a Git repo) |
| `pc -e` / `pc --edit` | Edit the default command library (supports combined short flags like `-ge`, `-pe`) |
| `pc -g -e` / `pc --global --edit` | Edit the global command library |
| `pc -p -e` / `pc --project --edit` | Edit the project command library |
| `pc init <fish\|bash\|pwsh\|zsh>` | Output the integration script for the specified shell |
| `pc -V` / `pc --version` | Show version |
| `pc -h` / `pc --help` | Show help |

Editing uses `$EDITOR` (supports arguments and quoted paths with spaces, such as `code --wait` or `"C:\Program Files\...\code.cmd" --wait`). If unset, it falls back to `vi` on Unix and `notepad` on Windows.

## Storage Format & Paths

One entry per line, with the name and command separated by a **Tab** (`<name><Tab><command>`), or by **2 or more consecutive spaces** when no Tab is present (e.g. when edited with `expandtab` enabled). When a Tab is present, it always takes priority and any additional tabs or spaces within the command are preserved as-is; blank lines are ignored, and non-empty lines with invalid format are skipped with a warning in the picker header. Windows `CRLF` line endings are handled automatically.

The config root directory defaults to `XDG_CONFIG_HOME`, falling back to `~/.config` across all platforms if unset or empty:

| Library | Path |
| --- | --- |
| Global | `<config-root>/project-commands/global.tsv` |
| Project | `<config-root>/project-commands/projects/<repo-name>-<hash>.tsv` |

`<hash>` is the first 8 hex characters of the SHA-256 digest of the normalized absolute Git root path, so repositories with the same directory name in different locations never collide without mirroring deep directory trees.

Examples:
- POSIX repo `/work/my-app` -> `~/.config/project-commands/projects/my-app-<hash>.tsv`
- Windows repo `C:/Users/alice/my-app` -> `~/.config/project-commands/projects/my-app-<hash>.tsv`

## Development & Verification

```sh
go vet ./...
go test -v ./...
./scripts/build.sh
```

## License

[MIT](LICENSE) © 2026 gucheen.

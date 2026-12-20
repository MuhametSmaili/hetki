# Changelog

## [Unreleased]

### Before you upgrade

Hetki no longer reads screen profiles. Files in `status.d` are ignored, and an
app that a profile matched shows no status until it sends OSC 7501 reports.
Current Kiro CLI versions send these reports. `hetki service status` points out
a leftover `status.d` directory, which you can delete.

### Added

- Setup for Claude Code and pi status on tmux 3.8 and earlier: Claude Code hooks
  and pi's `PI_PROGRAM_STATUS` setting. See
  [Agents that ask before reporting](docs/status.md#agents-that-ask-before-reporting).

### Removed

- Screen profiles, including the Kiro CLI 2.28 example profile. The status
  service no longer captures pane contents, and its tmux queries no longer
  include pane sizes.

## [v0.7.1] - 2026-12-18

### Fixed

- Status tracking works on tmux 3.8a. Hetki rejected it as an unsupported
  version, and Homebrew already ships it.
- Reading tmux state now has a size limit, so a very large tmux server cannot
  make Hetki use unbounded memory.

### Changed

- `hetki start` no longer sets the `@hetki_workspace_path` session option.
  Nothing in Hetki read it. If your own scripts use it, read the workspace path
  from your workspace files instead.
- `hetki start` applies a workspace in one pass, and creating a session from the
  picker no longer queries tmux a second time.

### Security

- Built with Go 1.27.5, which fixes an `encoding/json` advisory that
  govulncheck reports as reachable.

### Known issue

Claude Code status shows as unknown inside tmux 3.8 and earlier. Claude Code asks
the terminal whether it supports status reports, and turns them off when nothing
answers. tmux 3.8 does not answer. See
[#42](https://github.com/MuhametSmaili/hetki/issues/42).

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.7.0...v0.7.1)

## [v0.7.0] - 2026-11-22

### Before you upgrade

Named workspaces now use `$XDG_CONFIG_HOME/hetki/workspaces` when `XDG_CONFIG_HOME`
is an absolute path. If it is unset or relative, the default remains
`~/.config/hetki/workspaces`.

Hetki does not move existing files or search the old directory. If you set a
different `XDG_CONFIG_HOME`, move your workspace files or pass their old paths
with `--file`. See the [workspace guide](docs/workspaces.md#choose-a-workspace).

### Added

- In tree view, expand a split window to see and select its individual panes.
  Selecting the window still opens its active pane.
- Choose a working directory when creating a session in the picker. The
  directory starts with the selected item's working directory, or your home
  directory if no path is available, and supports tab completion.

### Changed

- Picker filtering does less work and allocates less memory for large lists.
- `hetki start` skips rewriting workspace metadata that is already up to date.
- The docs homepage now has interactive demos for the picker, status tracking,
  configuration, and workspaces. The getting-started guide includes a tmux popup
  example.

### Fixed

- Picker columns stay aligned while scrolling, even when long names move in or
  out of view.

### Known issue

On tmux 3.3 through 3.6b, creating a session or window with global `window-size`
set to `manual` can crash the tmux server and close its sessions. Use the default
`window-size latest` setting. This issue was fixed in tmux 3.7. See
[#26](https://github.com/MuhametSmaili/hetki/issues/26).

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.6.0...v0.7.0)

## [v0.6.0] - 2026-11-01

### Before you upgrade

Replace `--name` with a workspace name. Replace `--path` (`-p`) with `--file` (`-f`).

```sh
hetki start work
hetki save work
hetki start --file ./work.yaml --dry-run
```

For `start`, `-n` means `--dry-run`. Use `-d` for `--detach`. Use the full `--force` flag.

Replace `save --all` with `save --all-sessions` (`-a`). Use `-V`, not `-v`, to print the version.

Close old pickers before you upgrade. Then upgrade and run `hetki service restart`. The status protocol has changed.

Old usage history is ignored, not deleted.

### Added

- Set picker options, keys, and colors in `~/.config/hetki/config.yaml`. See [configuration](docs/configuration.md).
- Choose the first picker mode with `--mode normal` or `--mode filter`.
- `--height` opens the picker near the shell prompt. `--stay-open` keeps it open inside tmux.
- Use `hetki start --detach` to start a workspace without attaching.
- New guides. MIT license.

### Changed

- Each visit loses half its ranking weight every seven days.
- Switching to tree view expands all branches.

### Removed

- `hetki update`. Update with your original installation method.
- Jump mode. Use filter mode or normal mode.
- OSC 133 tracking. Use OSC 7501 support or a screen profile.

### Fixed

- Protect linked windows during workspace changes. Fixes [#12](https://github.com/MuhametSmaili/hetki/issues/12).
- Switch the correct tmux client. Keep the selected window or pane when tmux indexes change.
- Show, preview, and open the same pane in tree rows.
- Recover status after lost connections. Clear status when its process is no longer active.
- Keep other captures when one pane closes or its capture is too large.

### Security

- Optional attestation checks need an authenticated `gh` 2.102.0 or newer. Otherwise, the installer checks checksums and prints a warning.

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.5.0...v0.6.0)

## [v0.5.0] - 2026-10-22

### Before you upgrade

The v0.4.0 status service is incompatible with this release. Replacing the binary does not stop it.

1. Close all old Hetki pickers.
2. Identify and stop only the old Hetki status-daemon process for each tmux server. Keep tmux and its sessions running.
3. Open the new picker to start the new service.

`hetki service stop` cannot stop the incompatible v0.4.0 service.
Source builds require Go 1.27.3 or newer. Use mise to update mise-managed stable installations.

### Added

- Use `hetki service status`, `start`, `stop`, and `restart` to control the status service. Stopping it leaves tmux sessions running.
- Use `--prune-sessions` to delete sessions absent from the selected workspace. This can delete unrelated sessions and their running processes.
- The updater accepts `GH_TOKEN` or `GITHUB_TOKEN` for GitHub API requests.
- `hetki update --head` supports active, non-linked mise installations of `go:github.com/MuhametSmaili/hetki@main`.

Check session deletions first. Replace `your_workspace` with your workspace name:

```sh
hetki start -n your_workspace --prune-sessions --dry-run
```

Remove `--dry-run` to apply the changes. Hetki cannot undo them.

### Changed

- The picker uses two-line rows in narrow terminals.
- Status updates use fewer tmux requests.

<img width="1986" height="1146" alt="Hetki picker with narrow two-line rows" src="https://github.com/user-attachments/assets/561d2623-9ca8-4b20-9fef-7bbbf4d0827f" />

### Fixed

- Tree rows show the command, path, and status from the same pane.
- The picker keeps your selection when search results refresh.
- Closed status connections no longer prevent new connections.
- Startup commands no longer repeat when Hetki cannot read a pane's directory.

**Known issue:** `--force` can delete linked windows in other sessions. See [#12](https://github.com/MuhametSmaili/hetki/issues/12).

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.4.0...v0.5.0)

## [v0.4.0] - 2026-10-17

### Before you upgrade

`start` and `save` require either `-n` for a workspace name or `-p` for a YAML file:

```sh
hetki start -n work
hetki save -n work
hetki start -p ./.hetki.yaml
hetki save -p ./.hetki.yaml
```

Replace `hetki start work` with `hetki start -n work`. Automatic local-file discovery is removed.

Relative window paths use the session root. Relative pane paths use the window directory. Explicit session roots must resolve to existing absolute directories.

The picker starts in filter mode. Press `Esc` for normal mode. Use `A` to create a session and `Ctrl+R` to refresh.
Use `R`/`X` to rename/delete sessions and `r`/`x` for windows.

The Go module path has changed. Source builds require Go 1.27.2 or newer:

```sh
go install github.com/MuhametSmaili/hetki@v0.4.0
```

Use mise to update mise-managed installations.

### Added

- Find and select individual panes in the picker.
- Press `Ctrl+T` for flat or tree views. Press `Tab` for all panes or only status-tracked panes.
- Press `Alt+P` for a pane preview. Press `Ctrl+O` to return to the previous session.
- A shared service collects pane status. Status requires a supported app, shell integration, or a configured screen profile.
- Use `hetki update --head` to build the latest pushed `main` commit. This requires Go.

### Changed

- Saving keeps existing startup commands when Hetki can match the panes. It also saves pane zoom and layout presets.
- `hetki start --force` creates replacement windows before deleting old windows.

### Removed

- The `hetki switch` command. Use the picker instead.
- The updater's `--source` and `--pre` flags.

**Known issue:** `--force` can delete linked windows in other sessions. Hetki cannot undo partial changes. See [#12](https://github.com/MuhametSmaili/hetki/issues/12).

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.3.0...v0.4.0)

## [v0.3.0] - 2026-09-04

### Before you upgrade

- `hetki` now opens the picker. Use subcommands for other actions.
- The `list` command is removed. Use the picker instead.
- Workspace YAML validation is stricter. Correct any errors that Hetki reports.

This is an alpha release. Do not use it for critical work.

### Added

- Find workspaces, sessions, and windows by name or path in the new interactive picker.
- Frequently used items appear first.
- Use jump labels to select items, or open a row's actions menu.

<img width="940" height="511" alt="Hetki interactive picker" src="https://github.com/user-attachments/assets/0982704c-95db-49d9-9d52-76f9abae84f2" />

### Fixed

- Saving stops if another process has changed the workspace file. The newer file stays intact.

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.2.0...v0.3.0)

## [v0.2.0] - 2026-02-08

### Before you upgrade

- The command is now `hetki`, previously `muxie`. Update scripts and shortcuts.
- Rename local workspace files from `.muxie.yaml` to `.hetki.yaml`. Keep the extension if you use `.yml` or `.json`.
- Workspace `sessions` now uses a list. Each session needs a `name` and `windows`, with an optional `root` directory.

### Added

- Use `hetki switch` to select a session, window, or pane.
- Use `~` in paths for your home directory.
- Use the verbose flag for more detailed logs.

### Changed

- Errors no longer print the full command usage.
- Starting a workspace inside tmux switches the current client to the target session.

### Fixed

- Start a workspace when tmux is not running.
- Allow windows with duplicate names.
- Save the current session, or all sessions with `--all`, into an existing workspace.

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.1.2...v0.2.0)

## [v0.1.2] - 2026-01-18

### Before you upgrade

The updater now requires a Go installation. Updates for script-installed binaries are no longer supported in this version.

### Added

- Use `muxie list sessions --marker` to mark the current session or window. Supply the marker text after the flag.
- Use `muxie update --dry-run` to show the update command without running it.

### Security

- The updater no longer downloads and runs an installation script. It uses `go install` instead.

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.1.1...v0.1.2)

## [v0.1.1] - 2026-01-18

### Before you upgrade

- The command is now `muxie`, previously `tms`. Update scripts and shortcuts.
- Rename local workspace files from `.tms.yaml` to `.muxie.yaml`. Keep the extension if you use `.yml` or `.json`.

### Added

- Use `muxie update --source` to update through Go.

[All changes](https://github.com/MuhametSmaili/hetki/compare/v0.1.0...v0.1.1)

## [v0.1.0] - 2026-01-18

First release, under the command name `tms`.

### Added

- Start tmux sessions, windows, and panes from YAML or JSON workspace files.
- Save running sessions as workspaces.
- List workspaces and running sessions.
- Set window layouts, pane zoom, working directories, and startup commands.
- Use `--dry-run` to inspect a startup plan and `--force` to replace existing windows.
- Complete workspace names in the shell.

[All changes](https://github.com/MuhametSmaili/hetki/commits/v0.1.0)

[v0.7.1]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.7.1
[v0.7.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.7.0
[v0.6.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.6.0
[v0.5.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.5.0
[v0.4.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.4.0
[v0.3.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.3.0
[v0.2.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.2.0
[v0.1.2]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.1.2
[v0.1.1]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.1.1
[v0.1.0]: https://github.com/MuhametSmaili/hetki/releases/tag/v0.1.0

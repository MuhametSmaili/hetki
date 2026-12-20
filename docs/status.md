# Application status

The status service tracks application activity in tmux panes.
The picker starts it automatically and uses the same service across picker runs.
Closing the picker does not stop the service.

## Read the indicators

| Indicator        | Meaning                          |
| ---------------- | -------------------------------- |
| Animated spinner | The app is working.              |
| `?`              | The app needs input or approval. |
| `○`              | The app is idle.                 |
| `✓`              | The app reported success.        |
| `×`              | The app reported an error.       |
| `·`              | The current activity is unknown. |

Outcomes are temporary. They can change or disappear when the app sends new reports.

## Where status comes from

Hetki reads status reports that apps send through the OSC 7501 terminal protocol.
The app must support and enable these reports.
Hetki has no built-in logic for specific apps, and it does not read pane contents.

No status does not mean that an app is idle. Ordinary terminal output alone is not activity evidence.
After a restart, status can remain missing until the app sends another report.

The **Tracked** scope includes items with any current status.

## Agents that ask before reporting

Claude Code and pi report through OSC 7501 only after the terminal confirms support.
tmux 3.8 and earlier never confirm it in time, so these agents report nothing by default.
tmux 3.9 confirms support itself, and these agents then need no setup.

For Claude Code, add hooks that send the reports instead:

1. Copy [`hetki-status.sh`](https://github.com/MuhametSmaili/hetki/blob/main/integrations/claude-code/hetki-status.sh) to `~/.claude/hooks/` and make it executable.
2. Add the `hooks` from [`settings.json`](https://github.com/MuhametSmaili/hetki/blob/main/integrations/claude-code/settings.json) to `~/.claude/settings.json`.
3. Start a new Claude Code session in tmux.

The script writes each report to the pane that runs Claude Code. Outside tmux, it does nothing.

For pi, skip its support check by adding this line to your tmux configuration:

```tmux
set-environment -g PI_PROGRAM_STATUS 1
```

Reload the configuration, then start pi in a new pane.

## Tmux versions

Status tracking uses tmux's native protocol and checks the server version.
It supports the stable releases below. Other releases have no automatic fallback for status tracking.

<details>
<summary>Exact tmux releases</summary>

- `3.2`, `3.2a`, `3.3`, `3.3a`, `3.4`, `3.5`, `3.5a`.
- `3.6`, `3.6a`, `3.6b`, `3.7`, `3.7a`, `3.7b`, `3.7c`, `3.8`, `3.8a`.

</details>

## Manage the service

Commands use the tmux server selected by your environment.
Run them from the same tmux environment as the picker you want to inspect.

| Command                 | Behavior                                                                                    |
| ----------------------- | ------------------------------------------------------------------------------------------- |
| `hetki service status`  | Show the tmux socket, service state, build, and log path. Do not start tmux or the service. |
| `hetki service start`   | Start the service or reuse the running service from the same build.                         |
| `hetki service stop`    | Stop the service without stopping tmux sessions.                                            |
| `hetki service restart` | Restart the service, or start it if absent.                                                 |

Start, stop, and restart require a running tmux server.
The service stops when its tmux server exits or its executable is replaced.
An open picker starts the service again when needed.

<details>
<summary>Service recovery details</summary>

- The picker, start, and restart replace a service from another Hetki build.
- Cancellation or a timeout does not undo an accepted shutdown request.
- A restart failure after shutdown can leave the service stopped.

</details>

## Troubleshoot missing status

1. Press `Tab` to select All items with the default bindings.
2. Run `hetki service status` in the same tmux environment.
3. Check the reported tmux socket and build.
4. Check the reported log path for service errors.
5. Check that the app sends OSC 7501 reports.
   For Claude Code and pi on tmux 3.8 or earlier, see [Agents that ask before reporting](#agents-that-ask-before-reporting).

If the service is absent, run `hetki service start`.
If you need to replace a running build, run `hetki service restart`.
Then cause a new app status change and check the picker again.

A restart does not guarantee that missing or stale status is fixed.
When you report a problem, include the Hetki, tmux, and app versions.
Add service status and relevant log lines, but remove private paths and terminal contents.

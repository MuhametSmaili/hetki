#!/bin/sh
# Reports Claude Code's state to its tmux pane as an OSC 7501 status report,
# which Hetki reads. Claude Code reports by itself only when the terminal answers
# its OSC 7501 support query in time, and tmux 3.8 and earlier never answer it.
#
# Usage: hetki-status.sh <idle|working|blocked|done|error|clear> [kind]
# It always exits 0, so a failed report never interrupts Claude Code.

if [ -z "$TMUX" ] || [ -z "$TMUX_PANE" ]; then
    exit 0
fi

if ! tty=$(tmux display-message -p -t "$TMUX_PANE" '#{pane_tty}' 2>/dev/null); then
    exit 0
fi

if [ ! -w "$tty" ]; then
    exit 0
fi

report="state=$1:app=claude-code"
if [ -n "$2" ]; then
    report="$report:kind=$2"
fi

printf '\033]7501;%s\007' "$report" >"$tty" 2>/dev/null
exit 0

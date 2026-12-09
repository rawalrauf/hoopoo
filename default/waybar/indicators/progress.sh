#!/bin/bash

# Generic progress notifications - show the most recent operation's glyph
PROGRESS_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/hoopoo/progress"

if [[ ! -d $PROGRESS_DIR ]]; then
  echo '{"text": ""}'
  exit 0
fi

count=0
max_id=-1
latest_glyph=""
latest_percent=""
latest_title=""

for file in "$PROGRESS_DIR"/*.state; do
  [[ -f $file ]] || continue

  percent=$(jq -r '.percent // empty' "$file" 2>/dev/null)
  [[ $percent =~ ^[0-9]+$ ]] || continue

  state_id=$(jq -r '.notif_id // empty' "$file" 2>/dev/null)
  [[ $state_id =~ ^[0-9]+$ ]] || continue

  ((count++))

  # The most recently started operation has the highest notification id.
  # Use it so the indicator stably reflects the latest operation instead of
  # flipping between state files as they are rewritten each update.
  if ((state_id > max_id)); then
    max_id=$state_id
    latest_glyph=$(jq -r '.glyph // ""' "$file" 2>/dev/null)
    latest_percent=$percent
    latest_title=$(jq -r '.title // ""' "$file" 2>/dev/null)
  fi
done

if ((count == 0)); then
  echo '{"text": ""}'
  exit 0
fi

# Fall back to a generic glyph when the caller did not pass one
[[ -z $latest_glyph ]] && latest_glyph="󰦖"

if ((count == 1)); then
  if ((${#latest_title} > 30)); then
    latest_title="${latest_title:0:30}…"
  fi
  jq -nc --arg g "$latest_glyph" --arg p "$latest_percent" --arg t "$latest_title" \
    '{text: ($g + " " + $p + "%"), tooltip: $t, class: "active"}'
else
  jq -nc --arg g "$latest_glyph" --arg c "$count" \
    '{text: ($g + " " + $c), tooltip: ($c + " operations in progress"), class: "active"}'
fi

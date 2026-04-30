#!/usr/bin/env bash
# ECG / heartbeat waveform traced cell-by-cell from a contribution graph screenshot.
# Preview:
#   ./examples/ecg.sh
# Generate:
#   REPO_PATH=/tmp/ecg-graph GIT_EMAIL=you@example.com ./examples/ecg.sh --generate

if command -v github-grid-editor >/dev/null 2>&1; then
  BINARY="$(command -v github-grid-editor)"
else
  BINARY="$(dirname "$0")/../github-grid-editor"
fi
SET_CELLS="3:50,10:50,17:50,24:50,31:50,38:50,45:50,52:50,59:50,66:50,73:50,80:50,87:50,95:50,101:50,109:50,117:50,118:50,122:50,123:50,124:30,126:50,127:50,128:30,129:50,134:50,135:50,143:50,150:50,158:50,164:50,170:50,178:50,185:50,192:50,199:50,206:50,213:50,220:50,227:50,235:50,241:50,249:50,257:50,258:50,262:50,263:50,264:30,266:50,267:50,268:30,269:50,274:50,275:50,283:50,290:50,298:50,304:50,310:50,318:50,325:50,332:50,339:50,346:50,353:50,360:50,367:50"

generate=false
for arg in "$@"; do
  if [[ "$arg" == "--generate" ]]; then
    generate=true
    break
  fi
done

if $generate; then
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --path "${REPO_PATH:-/tmp/ecg-graph}" \
    --git-email "${GIT_EMAIL:?set GIT_EMAIL}" \
    --no-prompt \
    "$@"
else
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --show-final-dashboard \
    --no-prompt \
    --path /tmp/ecg-preview \
    "$@"
fi

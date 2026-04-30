#!/usr/bin/env bash
# Pac-Man pixel art traced cell-by-cell from a contribution graph screenshot.
# Preview:
#   ./examples/pacman.sh
# Generate:
#   REPO_PATH=/tmp/pacman-graph GIT_EMAIL=you@example.com ./examples/pacman.sh --generate

if command -v github-grid-editor >/dev/null 2>&1; then
  BINARY="$(command -v github-grid-editor)"
else
  BINARY="$(dirname "$0")/../github-grid-editor"
fi
SET_CELLS="58:5,59:5,60:5,64:5,65:5,66:5,67:5,68:5,70:5,71:5,72:5,73:5,74:5,75:5,76:5,77:5,78:5,79:5,81:5,82:5,83:5,84:5,85:5,86:5,88:5,89:5,90:5,92:5,96:5,115:5,121:5,122:5,123:5,129:5,157:5,163:5,164:5,165:5,171:5,199:5,205:5,206:5,207:5,213:5,225:5,226:5,227:5,228:5,229:5,231:5,232:5,234:5,235:5,238:5,239:5,240:5,241:5,242:5,243:5,245:5,246:5,248:5,249:5,253:5,254:5,255:5,256:5,257:5,281:5,282:5,283:5,284:5,285:5,287:5,288:5,290:5,291:5,294:5,295:5,296:5,297:5,298:5,299:5,301:5,302:5,304:5,305:5,309:5,310:5,311:5,312:5,313:5,339:5,345:5,346:5,347:5,353:5"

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
    --path "${REPO_PATH:-/tmp/pacman-graph}" \
    --git-email "${GIT_EMAIL:?set GIT_EMAIL}" \
    --no-prompt \
    "$@"
else
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --show-final-dashboard \
    --no-prompt \
    --path /tmp/pacman-preview \
    "$@"
fi

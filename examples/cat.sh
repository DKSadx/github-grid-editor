#!/usr/bin/env bash
# Cat pixel art traced cell-by-cell from a GitHub graph screenshot.
# Preview:
#   ./examples/cat.sh
# Generate:
#   REPO_PATH=/tmp/cat-graph GIT_EMAIL=you@example.com ./examples/cat.sh --generate

if command -v github-grid-editor >/dev/null 2>&1; then
  BINARY="$(command -v github-grid-editor)"
else
  BINARY="$(dirname "$0")/../github-grid-editor"
fi
SET_CELLS="59:50,60:50,61:50,62:50,64:50,65:50,66:5,67:5,68:5,69:5,70:50,71:5,72:5,73:5,74:5,75:5,76:5,78:50,79:5,80:5,81:50,82:5,83:5,86:50,87:5,88:5,89:5,90:50,93:50,94:5,95:5,96:50,97:5,100:50,101:5,102:5,103:5,104:50,106:50,107:5,108:5,109:50,110:5,111:5,112:50,113:5,114:5,115:5,116:5,117:5,118:5,120:50,121:50,122:5,123:5,124:5,125:5,129:50,130:50,131:50,132:50,145:50,146:50,152:50,215:50,222:50,223:50,234:50,235:50,236:50,237:50,239:50,240:50,241:5,242:5,243:5,244:5,245:50,246:5,247:5,248:5,249:5,250:5,251:5,253:50,254:5,255:5,256:50,257:5,258:5,261:50,262:5,263:5,264:5,265:50,268:50,269:5,270:5,271:50,272:5,275:50,276:5,277:5,278:5,279:50,281:50,282:5,283:5,284:50,285:5,286:5,287:50,288:5,289:5,290:5,291:5,292:5,293:5,295:50,296:50,297:5,298:5,299:5,300:5,304:50,305:50,306:50,307:50"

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
    --path "${REPO_PATH:-/tmp/cat-graph}" \
    --git-email "${GIT_EMAIL:?set GIT_EMAIL}" \
    --no-prompt \
    "$@"
else
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --show-final-dashboard \
    --no-prompt \
    --path /tmp/cat-preview \
    "$@"
fi

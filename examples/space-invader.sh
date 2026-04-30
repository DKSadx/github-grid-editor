#!/usr/bin/env bash
# Three Space Invaders equally distributed across the contribution graph.
# Preview:
#   ./examples/space-invader.sh
# Generate:
#   REPO_PATH=/tmp/space-invader-graph GIT_EMAIL=you@example.com ./examples/space-invader.sh --generate

if command -v github-grid-editor >/dev/null 2>&1; then
  BINARY="$(command -v github-grid-editor)"
else
  BINARY="$(dirname "$0")/../github-grid-editor"
fi
SET_CELLS="31:50,32:50,33:50,37:50,38:50,43:50,44:50,45:50,46:50,47:50,49:50,50:50,52:50,53:50,55:50,57:50,58:50,59:50,60:50,64:50,65:50,66:50,67:50,71:50,72:50,73:50,74:50,77:50,78:50,80:50,81:50,83:50,85:50,86:50,87:50,88:50,89:50,93:50,94:50,101:50,102:50,103:50,143:50,144:50,145:50,149:50,150:50,155:50,156:50,157:50,158:50,159:50,161:50,162:50,164:50,165:50,167:50,169:50,170:50,171:50,172:50,176:50,177:50,178:50,179:50,183:50,184:50,185:50,186:50,189:50,190:50,192:50,193:50,195:50,197:50,198:50,199:50,200:50,201:50,205:50,206:50,213:50,214:50,215:50,255:50,256:50,257:50,261:50,262:50,267:50,268:50,269:50,270:50,271:50,273:50,274:50,276:50,277:50,279:50,281:50,282:50,283:50,284:50,288:50,289:50,290:50,291:50,295:50,296:50,297:50,298:50,301:50,302:50,304:50,305:50,307:50,309:50,310:50,311:50,312:50,313:50,317:50,318:50,325:50,326:50,327:50"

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
    --path "${REPO_PATH:-/tmp/space-invader-graph}" \
    --git-email "${GIT_EMAIL:?set GIT_EMAIL}" \
    --no-prompt \
    "$@"
else
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --show-final-dashboard \
    --no-prompt \
    --path /tmp/space-invader-preview \
    "$@"
fi

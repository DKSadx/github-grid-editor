#!/usr/bin/env bash
# Sound equalizer — irregular bar heights (2–7 rows) across 52 columns,
# mimicking an audio spectrum analyzer with natural peaks and sudden drops.
# Each bar's brightness is relative to its own height: the top cell is always
# the brightest and the bottom always the darkest, regardless of absolute row.
# Quartile thresholds: top 25% → 50 commits, next → 20, next → 8, bottom → 3.
# Preview:
#   ./examples/equalizer.sh
# Generate:
#   REPO_PATH=/tmp/equalizer-graph GIT_EMAIL=you@example.com ./examples/equalizer.sh --generate

if command -v github-grid-editor >/dev/null 2>&1; then
  BINARY="$(command -v github-grid-editor)"
else
  BINARY="$(dirname "$0")/../github-grid-editor"
fi
SET_CELLS="4:50,5:8,6:3,9:50,10:20,11:8,12:3,13:3,14:50,15:50,16:20,17:8,18:8,19:3,20:3,22:50,23:50,24:20,25:8,26:3,27:3,31:50,32:20,33:8,34:3,35:50,36:50,37:20,38:8,39:8,40:3,41:3,44:50,45:20,46:8,47:3,48:3,53:50,54:8,55:3,61:50,62:3,66:50,67:20,68:8,69:3,71:50,72:50,73:20,74:8,75:3,76:3,77:50,78:50,79:20,80:8,81:8,82:3,83:3,86:50,87:20,88:8,89:3,90:3,95:50,96:8,97:3,101:50,102:20,103:8,104:3,106:50,107:50,108:20,109:8,110:3,111:3,117:50,118:3,119:50,120:50,121:20,122:8,123:8,124:3,125:3,127:50,128:50,129:20,130:8,131:3,132:3,136:50,137:20,138:8,139:3,144:50,145:8,146:3,149:50,150:20,151:8,152:3,153:3,154:50,155:50,156:20,157:8,158:8,159:3,160:3,164:50,165:20,166:8,167:3,173:50,174:3,178:50,179:20,180:8,181:3,182:50,183:50,184:20,185:8,186:8,187:3,188:3,191:50,192:20,193:8,194:3,195:3,200:50,201:8,202:3,208:50,209:3,211:50,212:50,213:20,214:8,215:3,216:3,217:50,218:50,219:20,220:8,221:8,222:3,223:3,227:50,228:20,229:8,230:3,235:50,236:8,237:3,240:50,241:20,242:8,243:3,244:3,245:50,246:50,247:20,248:8,249:8,250:3,251:3,256:50,257:8,258:3,264:50,265:3,269:50,270:20,271:8,272:3,274:50,275:50,276:20,277:8,278:3,279:3,280:50,281:50,282:20,283:8,284:8,285:3,286:3,289:50,290:20,291:8,292:3,293:3,298:50,299:8,300:3,301:50,302:50,303:20,304:8,305:8,306:3,307:3,309:50,310:50,311:20,312:8,313:3,314:3,318:50,319:20,320:8,321:3,327:50,328:3,331:50,332:20,333:8,334:3,335:3,336:50,337:50,338:20,339:8,340:8,341:3,342:3,346:50,347:20,348:8,349:3,354:50,355:8,356:3,359:50,360:20,361:8,362:3,363:3"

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
    --path "${REPO_PATH:-/tmp/equalizer-graph}" \
    --git-email "${GIT_EMAIL:?set GIT_EMAIL}" \
    --no-prompt \
    "$@"
else
  "$BINARY" \
    --set-cells "$SET_CELLS" \
    --show-final-dashboard \
    --no-prompt \
    --path /tmp/equalizer-preview \
    "$@"
fi

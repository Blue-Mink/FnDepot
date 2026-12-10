#!/bin/bash
# Install Magpie update-request consumer (root). Idempotent.
#  - copies trigger wrapper to @appdata (root-owned, not managed by FPK)
#  - installs path+service units; redirects existing daily timer service to the wrapper
#  - reloads systemd and enables the path unit
set -eu
SRC_DIR="$(cd "$(dirname "$0")" && pwd)"
VAR="/vol1/@appdata/magpie"
UNIT_DIR="/etc/systemd/system"
log() { echo "[$(date '+%F %T')] [install-update-trigger] $*"; }

[ -d "$VAR" ] || { log "ERROR: $VAR not found"; exit 1; }
[ "$(id -u)" = "0" ] || { log "ERROR: must run as root"; exit 1; }

install -o root -g root -m 0755 "$SRC_DIR/magpie-update-trigger.sh" "$VAR/magpie-update-trigger.sh"
install -o root -g root -m 0644 "$SRC_DIR/magpie-update-trigger.path" "$UNIT_DIR/magpie-update-trigger.path"
install -o root -g root -m 0644 "$SRC_DIR/magpie-update-trigger.service" "$UNIT_DIR/magpie-update-trigger.service"

# Redirect the daily service to our wrapper so AUTO_UPDATE=0 is honored.
if [ -f "$UNIT_DIR/magpie-autoupdate.service" ]; then
    cp -n "$UNIT_DIR/magpie-autoupdate.service" "$UNIT_DIR/magpie-autoupdate.service.bak-trigger" 2>/dev/null || true
    sed -i 's#^ExecStart=.*autoupdate\.sh#ExecStart=/bin/bash /vol1/@appdata/magpie/magpie-update-trigger.sh#' \
        "$UNIT_DIR/magpie-autoupdate.service"
fi

systemctl daemon-reload
systemctl enable --now magpie-update-trigger.path
log "installed. path=$(systemctl is-active magpie-update-trigger.path) timer=$(systemctl is-active magpie-autoupdate.timer 2>/dev/null || echo none)"

#!/bin/bash
# Magpie 更新请求消费者（root）。唯一更新引擎仍是 autoupdate.sh；这里只负责：
#   1) update-request 触发文件 → 调用一次 autoupdate.sh
#   2) autoupdate.conf 的 AUTO_UPDATE=0/1 → 控制每日 timer 是否真正执行
# 由 systemd path unit（update-request 出现）触发；不做第二套下载/重启逻辑。
set -u
VAR="/vol1/@appdata/magpie"
AUTO="$VAR/autoupdate.conf"
REQ="$VAR/update-request"
LOG="$VAR/autoupdate.log"
log() { echo "[$(date '+%F %T')] [trigger] $*" >> "$LOG" 2>/dev/null; }

# 一键更新请求优先：即使 AUTO_UPDATE=0，用户显式点「一键更新」也必须执行。
if [ -f "$REQ" ]; then
    rm -f "$REQ"
    log "收到一键更新请求，调用 autoupdate.sh"
    /bin/bash "$VAR/autoupdate.sh" >> "$LOG" 2>&1
    log "更新请求处理结束"
    exit 0
fi

# 无请求 = 每日定时器调用：仅当未显式关闭时执行定期检查
if [ -f "$AUTO" ] && grep -q '^AUTO_UPDATE=0' "$AUTO" 2>/dev/null; then
    log "自动更新已关闭（AUTO_UPDATE=0），跳过本次每日检查"
    exit 0
fi
log "定时器触发的每日更新检查"
/bin/bash "$VAR/autoupdate.sh" >> "$LOG" 2>&1
/bin/bash "$VAR/autoupdate.sh" >> "$LOG" 2>&1
log "更新请求处理结束"

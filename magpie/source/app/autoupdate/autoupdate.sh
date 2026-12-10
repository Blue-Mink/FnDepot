#!/bin/bash
# magpie 自动更新（方案 D：绕过 usemagpie.ai，走 GitHub API + gh-proxy 镜像 + SHA256SUMS 校验）
# 由 systemd timer 以 root 调度。二进制为纯官方（1.1.17 起），CSS 适配在 sidecar 层。
# usemagpie.ai 的 SHA 校验接口被墙（Cloudflare IPv4 超时 / IPv6 不通），故不用
# `magpie update`（它下载前必访问 usemagpie.ai/api/latest 拿 SHA，会卡死），改为：
#   GitHub API 拿最新 release tag → gh-proxy 下载 SHA256SUMS + 二进制 → 校验 → 替换 → 重启
# 更新后校验新版本真正 running（应用中心 running 且网关端口在听），失败自动回滚旧二进制；
# 成功则清理历史 .bak 备份，只保留最近 1 个（上一个版本）作为回滚点。

APP="magpie"
BIN="/vol1/@appcenter/magpie/bin/magpie"
VAR="/vol1/@appdata/magpie"
XBASE="$VAR/data"
MIRROR="${MAGPIE_UPDATE_MIRROR:-https://gh-proxy.com/}"
LOG="$VAR/autoupdate.log"
LOCK="$VAR/autoupdate.lock"
TMPD="$(mktemp -d)"

log() { echo "[$(date '+%F %T')] $*" >> "$LOG" 2>/dev/null; }

exec 9>"$LOCK"
if ! flock -n 9; then
    log "另一实例在跑，跳过"
    exit 0
fi

# 架构：amd64 / arm64
case "$(uname -m)" in
    x86_64)  ARCH="amd64";  ASSET="magpie-cli-linux-amd64" ;;
    aarch64) ARCH="arm64";  ASSET="magpie-cli-linux-arm64" ;;
    *) log "不支持的架构 $(uname -m)"; exit 1 ;;
esac

log "=== 自动更新检查开始（arch=$ARCH）==="

# 1. 当前版本
CUR="$("$BIN" --version 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)"
[ -n "$CUR" ] || { log "拿不到当前版本"; exit 1; }
log "当前版本 $CUR"

# 2. 最新 release tag（GitHub API，Fastly 可达）
LATEST_JSON="$(curl -s -m 25 "https://api.github.com/repos/yetone/magpie-releases/releases/latest")"
LATEST="$(echo "$LATEST_JSON" | grep -oE '"tag_name":\s*"v[0-9.]+"' | grep -oE 'v[0-9.]+' | head -1)"
[ -n "$LATEST" ] || { log "拿不到最新版本（GitHub API 失败）"; exit 1; }
LATEST_NUM="${LATEST#v}"
log "最新版本 $LATEST_NUM"

# 3. 比较版本
if [ "$CUR" = "$LATEST_NUM" ]; then
    log "无更新（已是 $CUR）"
    rm -rf "$TMPD"
    exit 0
fi
log "发现新版本 $LATEST_NUM（当前 $CUR），开始更新"

# 4. 下载 SHA256SUMS（走 gh-proxy 镜像）
SUM_URL="${MIRROR}https://github.com/yetone/magpie-releases/releases/download/${LATEST}/SHA256SUMS"
if ! curl -sL -m 40 "$SUM_URL" -o "$TMPD/SHA256SUMS" 2>> "$LOG"; then
    log "下载 SHA256SUMS 失败"
    rm -rf "$TMPD"; exit 1
fi
EXPECTED="$(awk -v a="$ASSET" '$2==a {print $1}' "$TMPD/SHA256SUMS")"
[ -n "$EXPECTED" ] || { log "SHA256SUMS 里没有 $ASSET"; rm -rf "$TMPD"; exit 1; }
log "期望 SHA256 $EXPECTED"

# 5. 下载二进制（gh-proxy，多连接加速）
BIN_URL="${MIRROR}https://github.com/yetone/magpie-releases/releases/download/${LATEST}/${ASSET}"
if command -v aria2c >/dev/null 2>&1; then
    aria2c -x16 -s16 --max-tries=5 --connect-timeout=15 -d "$TMPD" -o "$ASSET" "$BIN_URL" >> "$LOG" 2>&1
else
    curl -sL -m 120 "$BIN_URL" -o "$TMPD/$ASSET" 2>> "$LOG"
fi
[ -s "$TMPD/$ASSET" ] || { log "下载二进制失败"; rm -rf "$TMPD"; exit 1; }

# 6. 校验 SHA256
GOT="$(sha256sum "$TMPD/$ASSET" | awk '{print $1}')"
if [ "$GOT" != "$EXPECTED" ]; then
    log "SHA256 校验失败：期望 $EXPECTED 实际 $GOT"
    rm -rf "$TMPD"; exit 1
fi
log "SHA256 校验通过"

# 7. 备份旧二进制 + 替换（用 mv/rename 原子替换，避免 Text file busy：serve 进程正在跑，
#    cp 原地覆盖可执行文件会被内核拒；rename 换 inode 则不受影响）
mv "$BIN" "$BIN.bak-$CUR"
chmod 755 "$TMPD/$ASSET"
chown magpie:AppUsers "$TMPD/$ASSET" 2>/dev/null
if ! mv "$TMPD/$ASSET" "$BIN"; then
    log "替换二进制失败"
    mv "$BIN.bak-$CUR" "$BIN" 2>/dev/null
    rm -rf "$TMPD"; exit 1
fi
log "二进制已替换为 $LATEST_NUM"

# 8. 重启 serve（替换不自动重启）
appcenter-cli stop "$APP" >> "$LOG" 2>&1
sleep 3
appcenter-cli start "$APP" >> "$LOG" 2>&1

# 9. 验证新版本真正可用：应用中心 running 且网关端口在听，失败自动回滚。
#    轮询最多 60s（20 次 × 3s）。端口从 ports.conf 读，避免网络探活抖动误判。
. /var/apps/$APP/etc/ports.conf 2>/dev/null || true
[ -n "$GW_PORT" ] || GW_PORT=36141
OK=0
for i in $(seq 1 20); do
    sleep 3
    STATE="$(appcenter-cli status "$APP" 2>&1 | head -1)"
    if echo "$STATE" | grep -q "running"; then
        if timeout 2 bash -c "exec 3<>/dev/tcp/127.0.0.1/$GW_PORT" 2>/dev/null; then
            OK=1
            break
        fi
    fi
done

if [ "$OK" != "1" ]; then
    log "新版本 $LATEST_NUM 启动失败（状态=$STATE），回滚到 $CUR"
    appcenter-cli stop "$APP" >> "$LOG" 2>&1
    sleep 2
    mv "$BIN" "$BIN.bad-$LATEST_NUM"
    mv "$BIN.bak-$CUR" "$BIN"
    appcenter-cli start "$APP" >> "$LOG" 2>&1
    sleep 5
    RB_STATE="$(appcenter-cli status "$APP" 2>&1 | head -1)"
    log "回滚完成：版本=$CUR，状态=$RB_STATE"
    rm -rf "$TMPD"
    exit 1
fi

NEWVER="$("$BIN" --version 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)"
log "重启完成：版本=$NEWVER，状态=$STATE"

# 10. 清理历史 .bak 备份，只保留最近 1 个（当前 .bak-$CUR 作为唯一回滚点）
for f in "$BIN".bak-*; do
    [ -e "$f" ] || continue
    [ "$f" = "$BIN.bak-$CUR" ] && continue
    rm -f "$f"
done

rm -rf "$TMPD"

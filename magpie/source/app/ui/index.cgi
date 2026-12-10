#!/bin/bash
# Magpie — fnOS CGI 双入口
#   /cgi/ThirdParty/magpie/index.cgi/     → Web 控制台（302 携带 ?k= 访问密钥，未运行时自动拉起）
#   /cgi/ThirdParty/magpie/index.cgi/gw/  → API 网关说明页（地址/默认密钥/接口清单/示例）
APPNAME="magpie"
ETC="/var/apps/${APPNAME}/etc"
VAR="/var/apps/${APPNAME}/var"
[ -f "${ETC}/ports.conf" ] && . "${ETC}/ports.conf"
WEB_PORT="${WEB_PORT:-36140}"
GW_PORT="${GW_PORT:-36141}"

lan_host() {
    local h="${SERVER_ADDR:-}"
    if [ -z "$h" ] || [ "$h" = "127.0.0.1" ] || [ "$h" = "::1" ]; then
        h="$(ip route get 1 2>/dev/null | grep -oP 'src \K[\d.]+')"
    fi
    echo "${h:-127.0.0.1}"
}

port_up() { timeout 2 bash -c "exec 3<>/dev/tcp/127.0.0.1/$1" 2>/dev/null; }

# magpie-opt:update-v2 — run-as=root CGI 直接后台调现成 autoupdate.sh（SHA256 校验+回滚），
# 不再写没人消费的 update-request；状态落 update-status 供页面轮询。
UPDATE_DIR="${VAR}"
AUTO_SCRIPT="/vol1/@appdata/magpie/autoupdate.sh"
AUTO_UNIT="magpie-autoupdate.timer"
STATUS_FILE="$UPDATE_DIR/update-status"

# 读最新更新状态 + 自动更新开关（timer enabled 与否）
update_status_line() {
    local s="尚未更新过"
    [ -f "$STATUS_FILE" ] && s="$(head -c 200 "$STATUS_FILE" 2>/dev/null | tr '\n' ' ')"
    local auto="关闭"
    systemctl is-enabled "$AUTO_UNIT" >/dev/null 2>&1 && auto="开启"
    echo "自动更新：${auto} · ${s}"
}

# 后台异步：root CGI 直接 setsid 调 autoupdate.sh，避开 CGI 超时；脚本内 flock 防重入；
# wrapper 把开始/结束时间落状态文件。用 echo 写状态，避免转义歧义。
run_update_bg() {
    mkdir -p "$UPDATE_DIR" 2>/dev/null || return 1
    echo "开始更新 $(date '+%F %T')" > "$STATUS_FILE" 2>/dev/null
    if [ -x "$AUTO_SCRIPT" ]; then
        setsid /bin/bash -c 'A="$1"; S="$2"; /bin/bash "$A" >>/vol1/@appdata/magpie/autoupdate.log 2>&1; rc=$?; echo "上次更新 $(date "+%F %T") 完成(rc=$rc)" >> "$S"' _ "$AUTO_SCRIPT" "$STATUS_FILE" </dev/null >/dev/null 2>&1 &
    else
        echo "更新脚本缺失：$AUTO_SCRIPT" >> "$STATUS_FILE" 2>/dev/null
    fi
}

trigger_toggle_auto() {
    local enable="$1"
    if [ "$enable" = "1" ]; then
        systemctl enable --now "$AUTO_UNIT" >/dev/null 2>&1
    else
        systemctl disable --now "$AUTO_UNIT" >/dev/null 2>&1
    fi
}

ensure_running() {
    local p="$1"
    port_up "$p" && return 0
    /var/apps/${APPNAME}/cmd/main start >/dev/null 2>&1
    local i=0
    while ! port_up "$p" && [ $i -lt 25 ]; do sleep 1; i=$((i+1)); done
    port_up "$p"
}

# ---------- 接口清单（美化 JSON） ----------
if case "/${PATH_INFO:-}" in */api*) true;; *) false;; esac; then
    ensure_running "$GW_PORT" >/dev/null 2>&1
    API_JSON="$(curl -s --max-time 3 -H 'Accept: application/json' "http://127.0.0.1:${GW_PORT}/" 2>/dev/null)"
    PRETTY="$(printf '%s' "$API_JSON" | python3 -c 'import sys,json;print(json.dumps(json.load(sys.stdin),ensure_ascii=False,indent=2))' 2>/dev/null)"
    [ -z "$PRETTY" ] && PRETTY="${API_JSON:-（网关未返回数据）}"
    ESCAPED="$(printf '%s' "$PRETTY" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g')"
    echo "Content-Type: text/html; charset=utf-8"
    echo "Cache-Control: no-store"
    echo
    cat <<HTML
<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>Magpie API · 接口清单</title>
<style>
*{box-sizing:border-box}
body{margin:0;background:#0f1420;color:#e6eaf2;font:14px/1.6 system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;-webkit-text-size-adjust:100%}
.wrap{max-width:860px;margin:0 auto;padding:1.4rem 1rem 2.4rem}
h1{font-size:1.2rem;margin:0 0 .3rem}
.sub{color:#9aa6b8;margin:0 0 1rem;font-size:13px}
pre{background:#0b111c;border:1px solid #212c3b;border-radius:10px;padding:.8rem .9rem;margin:0 0 1rem;
  font:12px/1.6 ui-monospace,Consolas,monospace;color:#cfe3ff;overflow-x:auto;white-space:pre-wrap;word-break:break-all}
a{color:#4f8bff;text-decoration:none}
</style></head><body><div class="wrap">
<h1>Magpie API · 接口清单</h1>
<p class="sub">来自网关实时返回的 JSON（美化显示）</p>
<pre>${ESCAPED}</pre>
<p class="sub"><a href="/cgi/ThirdParty/magpie/index.cgi/gw/">← 返回网关说明</a></p>
</div></body></html>
HTML
    exit 0
fi

# ---------- 网关说明页 ----------
if case "/${PATH_INFO:-}" in *gw*) true;; *) false;; esac; then
    if [ "${REQUEST_METHOD:-GET}" = "POST" ]; then
        case "${QUERY_STRING:-}" in
            *do=update*) run_update_bg ;;
            *do=auto-on*) trigger_toggle_auto 1 ;;
            *do=auto-off*) trigger_toggle_auto 0 ;;
        esac
        echo "Status: 303 See Other"
        echo "Location: /cgi/ThirdParty/magpie/index.cgi/gw/"
        echo "Cache-Control: no-store"
        echo
        exit 0
    fi
    HOST="$(lan_host)"
    ensure_running "$GW_PORT"
    # 解析真源 caller-keys.json（与 Web 控制台「Gateway」页同一数据源），列出全部网关密钥
    CALLER_KEYS="${VAR}/data/config/magpie/caller-keys.json"
    GWKEY=""
    KEYS_HTML=""
    if [ -f "$CALLER_KEYS" ]; then
        # python3 输出：第 1 行 = 首个密钥 secret（调用示例用）；后续行 = 密钥列表 HTML
        PARSED="$(python3 - "$CALLER_KEYS" <<'PYEOF'
import json, sys, html, subprocess
keys = []
try:
    keys = json.load(open(sys.argv[1]))
except Exception:
    keys = []
first = ""
rows = []
def mask(sec):
    if len(sec) <= 10:
        return (sec[:2] + "••••" + sec[-2:]) if sec else ""
    return sec[:6] + "••••" + sec[-4:]
for k in keys:
    if not isinstance(k, dict):
        continue
    name = str(k.get("name", "?"))
    secret = str(k.get("secret", ""))
    if not first and secret:
        first = secret
    badge = ""
    if k.get("lan"):
        badge = ' <span class="tag">局域网</span>'
    if k.get("read_only"):
        badge += ' <span class="tag">只读</span>'
    rows.append(
        '<dt>' + html.escape(name) + badge + '</dt>'
        '<dd class="cmd copy-row"><span class="copy-val" data-full="' + html.escape(secret, quote=True) + '">' + html.escape(mask(secret)) + '</span>'
        '<button type="button" class="copybtn" onclick="copyVal(this)">复制全文</button></dd>'
    )
try:
    out = subprocess.check_output(["/vol1/@appcenter/magpie/bin/magpie", "--version"], timeout=3, stderr=subprocess.DEVNULL, text=True)
    core = next((x.strip() for x in out.splitlines() if x.strip()), "未知") or "未知"
except Exception:
    core = "未知"
sys.stdout.write(first + "\n")
sys.stdout.write(core + "\n")
sys.stdout.write("\n".join(rows))
PYEOF
)"
        GWKEY="$(printf '%s\n' "$PARSED" | sed -n '1p')"
        CORE_VERSION="$(printf '%s\n' "$PARSED" | sed -n '2p')"
        KEYS_HTML="$(printf '%s\n' "$PARSED" | sed -n '3,$p')"
        PKG_VERSION="$(sed -n 's/^version[[:space:]]*=[[:space:]]*//p' /var/apps/magpie/manifest 2>/dev/null | head -1)"
        [ -n "$PKG_VERSION" ] || PKG_VERSION="未知"
    fi
    # 取 JSON 形态的接口清单（Accept: application/json），避免把整页 HTML 嵌进来
    API_JSON="$(curl -s --max-time 3 -H 'Accept: application/json' "http://127.0.0.1:${GW_PORT}/" 2>/dev/null)"
    API_TAGS="$(printf '%s' "$API_JSON" \
        | sed -n 's/.*"apis":\[\([^]]*\)\].*/\1/p' \
        | tr ',' '\n' | tr -d '"' \
        | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' \
        | grep -v '^$' \
        | sed 's#.*#<span class="tag">&</span>#')"
    [ -z "$API_TAGS" ] && API_TAGS="（服务未就绪，稍后刷新）"
    if port_up "$GW_PORT"; then
        GW_STATE="运行中"
        GW_STATE_CLS="ok"
        REFRESH_META=""
    else
        GW_STATE="未运行（已尝试自动启动，5 秒后自动重试）"
        GW_STATE_CLS="bad"
        REFRESH_META='<meta http-equiv="refresh" content="5">'
    fi
    echo "Content-Type: text/html; charset=utf-8"
    echo "Cache-Control: no-store"
    echo
    cat <<HTML
<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
${REFRESH_META}
<title>Magpie API 网关</title>
<style>
*{box-sizing:border-box}
body{margin:0;background:#0f1420;color:#e6eaf2;font:14px/1.6 system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;-webkit-text-size-adjust:100%}
.wrap{max-width:860px;margin:0 auto;padding:2.2rem 1.4rem 3rem}
h1{font-size:1.35rem;margin:0 0 .3rem;line-height:1.35}
.sub{color:#9aa6b8;margin:0 0 1.4rem}
.card{background:#161c28;border:1px solid #242f41;border-radius:12px;padding:1rem 1.2rem;margin-bottom:1rem}
.card h2{font-size:.95rem;margin:0 0 .6rem;color:#c8d2e4}
.cmd{background:#0b111c;border:1px solid #212c3b;border-radius:8px;padding:.55rem .8rem;
  font:12.5px/1.55 ui-monospace,Consolas,monospace;color:#e6eaf2;overflow-x:auto;white-space:pre-wrap;word-break:break-all}
.kv{display:grid;grid-template-columns:max-content minmax(0,1fr);gap:.5rem .9rem;align-items:baseline;margin:.3rem 0}
.kv dt{color:#9aa6b8;white-space:nowrap}
.kv dd{margin:0;min-width:0;overflow-wrap:anywhere;word-break:break-word}
.kv dd.cmd{padding:.35rem .6rem}
.copy-row{display:flex;align-items:center;gap:.5rem;min-width:0}
.copy-row .copy-val{flex:1 1 auto;min-width:0;overflow-wrap:anywhere;word-break:break-word}
.copybtn{flex:0 0 auto;background:#1c2635;border:1px solid #2c3a4e;border-radius:6px;color:#cfe3ff;
  font:12px/1.5 system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;
  padding:.2rem .65rem;cursor:pointer;min-width:4.2em;white-space:nowrap}
.copybtn:hover{background:#253144;border-color:#3a4c66}
.copybtn.ok{color:#3ddc84;border-color:#2c5a3e}
.actbtn{display:inline-block;background:#1c2635;border:1px solid #2c3a4e;border-radius:6px;color:#cfe3ff;
  font:12.5px/1.5 system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;
  padding:.35rem .8rem;cursor:pointer;margin:.25rem .4rem .25rem 0;text-decoration:none}
.actbtn:hover{background:#253144;border-color:#3a4c66}
.actbtn.primary{background:#2b5fd9;border-color:#3a72ef;color:#fff}
a{color:#4f8bff;text-decoration:none;word-break:break-all}
.tag{display:inline-block;background:#1c2635;border:1px solid #2c3a4e;border-radius:6px;
  padding:.15rem .55rem;margin:.15rem .3rem .15rem 0;font:12px ui-monospace,Consolas,monospace;color:#9fd3ff;word-break:break-all}
.ok{color:#3ddc84}.bad{color:#ff7a7a}
@media (max-width:520px){
  .wrap{padding:1.2rem .9rem 2rem}
  h1{font-size:1.18rem}
  .sub{font-size:13px}
  .card{padding:.85rem .9rem}
  .kv{grid-template-columns:1fr;gap:0}
  .kv dt{margin-top:.6rem;font-size:12.5px}
  .kv dd{margin-bottom:.1rem}
  .cmd{font-size:12px}
}
</style></head><body><div class="wrap">
<h1>Magpie API 网关</h1>
<p class="sub">OpenAI 兼容端点（上游 yetone/magpie）· 状态：<span class="${GW_STATE_CLS}">${GW_STATE}</span></p>
<div class="card"><h2>版本与更新</h2>
<dl class="kv">
<dt>包版本</dt><dd>${PKG_VERSION}（升级请到 飞牛应用中心 → Magpie）</dd>
<dt>内核版本</dt><dd>${CORE_VERSION}</dd>
<dt>更新状态</dt><dd>$(update_status_line)</dd>
</dl>
<p class="sub" style="margin:.7rem 0 .35rem">「一键更新」只更新内核二进制（走 gh-proxy 校验后替换，失败自动回滚）；包版本仍由飞牛应用中心管理。</p>
<form method="post" action="/cgi/ThirdParty/magpie/index.cgi/gw/?do=update" style="display:inline">
<button type="submit" class="actbtn primary">一键更新内核</button></form>
<form method="post" action="/cgi/ThirdParty/magpie/index.cgi/gw/?do=auto-on" style="display:inline">
<button type="submit" class="actbtn">开启自动更新</button></form>
<form method="post" action="/cgi/ThirdParty/magpie/index.cgi/gw/?do=auto-off" style="display:inline">
<button type="submit" class="actbtn">关闭自动更新</button></form>
</div>
<div class="card"><h2>网关地址与密钥</h2>
<dl class="kv">
<dt>网关地址</dt><dd class="copy-row"><span class="copy-val">http://${HOST}:${GW_PORT}/</span><button type="button" class="copybtn" onclick="copyVal(this)">复制</button></dd>
<dt>统一网关</dt><dd>http://${HOST}:5666/app/magpie/v1/…（需飞牛登录态，与上方同一后端）</dd>
${KEYS_HTML:-<dt>网关密钥</dt><dd class="cmd">（尚未生成，服务首启后自动创建）</dd>}
</dl></div>
<div class="card"><h2>调用示例</h2>
<div class="cmd">curl http://${HOST}:${GW_PORT}/v1/chat/completions \
  -H "Authorization: Bearer $(printf '%s' "${GWKEY:-}" | python3 -c 'import sys;s=sys.stdin.read().strip();print((s[:6]+"••••"+s[-4:]) if len(s)>10 else s)' 2>/dev/null)" \
  -H "Content-Type: application/json" \
  -d '{"model":"&lt;路由组或模型名&gt;","messages":[{"role":"user","content":"hi"}]}'</div></div>
<div class="card"><h2>支持的接口（来自网关实时返回）</h2>
${API_TAGS}</div>
<p class="sub"><a href="/cgi/ThirdParty/magpie/index.cgi/api">查看接口清单（美化 JSON）</a></p>
</div>
<script>
function copyVal(btn){
  var span = btn.previousElementSibling;
  var txt = span ? (span.getAttribute('data-full') || span.textContent) : '';
  if (navigator.clipboard && navigator.clipboard.writeText && window.isSecureContext) {
    navigator.clipboard.writeText(txt).then(function(){ mark(btn); }, function(){ fallback(txt, btn); });
  } else {
    fallback(txt, btn);
  }
}
function fallback(txt, btn){
  var ta = document.createElement('textarea');
  ta.value = txt;
  ta.setAttribute('readonly','');
  ta.style.position = 'fixed';
  ta.style.top = '0';
  ta.style.left = '0';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  ta.select();
  try { document.execCommand('copy'); } catch(e) {}
  document.body.removeChild(ta);
  mark(btn);
}
function mark(btn){
  var old = btn.textContent;
  btn.textContent = '已复制';
  btn.classList.add('ok');
  setTimeout(function(){ btn.textContent = old; btn.classList.remove('ok'); }, 1200);
}
</script>
</body></html>
HTML
    exit 0
fi

# ---------- Web 控制台 302 ----------
KEY="$(cat "${VAR}/web-key" 2>/dev/null)"
HOST="$(lan_host)"
TARGET="/app/magpie/"
if ! ensure_running "$WEB_PORT"; then
    echo "Content-Type: text/html; charset=utf-8"
    echo
    cat <<HTML
<!doctype html><html><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="refresh" content="5">
<title>Magpie</title>
<body style="font-family:sans-serif;padding:2rem">
<h3>Magpie 还没起来</h3>
<p>已尝试自动启动，5 秒后自动重试。若持续失败，请在应用中心启动 Magpie，
或查看应用数据目录下的 magpie.log。</p>
</body></html>
HTML
    exit 0
fi
echo "Status: 302 Found"
echo "Location: ${TARGET}"
echo "Cache-Control: no-store"
echo "Content-Type: text/html; charset=utf-8"
echo
cat <<HTML
<!doctype html><html><head><meta charset="utf-8">
<meta http-equiv="refresh" content="0;url=${TARGET}">
<title>Magpie</title></head>
<body style="font-family:sans-serif;padding:2rem">正在打开 Magpie 控制台…
<a href="${TARGET}">点此直达</a></body></html>
HTML
exit 0

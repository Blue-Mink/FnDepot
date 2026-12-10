#!/usr/bin/env python3
"""Tiny fnOS gateway sidecar for magpie.

Listens on a Unix socket consumed by fnOS open-gateway. After stripping the
/app/magpie prefix:
  /v1/*, /v1beta/*, /mcp/*  -> gateway API  (MAGPIE_GW_PORT)
  everything else           -> web server   (MAGPIE_WEB_PORT, UI + /api)

Web responses are rewritten so the browser stays under the prefix:
  - "/api/ string literals  -> "/app/magpie/api/
  - absolute Location headers and href/src="/ -> prefixed
  - one-shot ?k= injection: a GET without a magpie cookie and without a
    k parameter is signed in transparently (key read from local file,
    never echoed to the client).
The web UI navigates by query string (?view=...) with root-relative
assets, so no SPA basename handling is needed.
"""
import asyncio
import os
from urllib.parse import urlsplit

SOCK = os.environ.get("MAGPIE_GATEWAY_SOCK", "/vol1/@appcenter/magpie/magpie-gateway.sock")
UP = os.environ.get("MAGPIE_UPSTREAM_HOST", "127.0.0.1")
WEB_PORT = int(os.environ.get("MAGPIE_WEB_PORT", "36140"))
GW_PORT = int(os.environ.get("MAGPIE_GW_PORT", "36141"))
PREFIX = os.environ.get("MAGPIE_GATEWAY_PREFIX", "/app/magpie").rstrip("/")
KEYFILE = os.environ.get("MAGPIE_WEB_KEYFILE", "/var/apps/magpie/var/web-key")

GW_ROUTES = ("/v1/", "/v1beta/", "/mcp/")
HOP = {
    b"connection", b"keep-alive", b"proxy-authenticate", b"proxy-authorization",
    b"te", b"trailer", b"transfer-encoding", b"upgrade",
}
DROP_RESP = {b"x-frame-options"}
REWRITE_CT = (b"text/html", b"application/javascript", b"text/javascript", b"text/css")
P = PREFIX.encode("latin1")
# 第二个桌面入口 /app/magpie/gateway/：与主入口共用同一 socket 与 prefix，走子路径。
API_PREFIX = PREFIX + "/gateway"
API_CGI = os.environ.get("MAGPIE_API_CGI", os.path.join(os.path.dirname(SOCK), "ui", "index.cgi"))

# CSS 移动端适配：原 patch_magpie_css2.py 是「等长二进制补丁」，现下沉到响应层
# （sidecar 对 text/css 响应做同样的字符串替换）。上游 app.css 这两处写法会随
# 版本漂移，故用「命中才替换」的宽松方式——未命中（上游已自行修复/改写）时静默
# 跳过，不破坏其它 CSS。不依赖二进制，magpie 原生自更新后适配依然生效。
CSS_PATCHES = (
    (b"calc(6px + env(safe-area-inset-top))",
     b"calc(6px + min(env(safe-area-inset-top), 12px))"),
    (b"overflow-x: auto; overflow-y: hidden; overscroll-behavior-x: contain; scrollbar-width: none;",
     b"overflow-x: auto; overflow-y: hidden; overscroll-behavior-x: contain; scrollbar-width: none; padding-right: 12px;"),
)

# 追加式移动端适配：设置/关于页多控件行在窄屏下溢出。
# 根因：上游 .prefs .val 有 max-width:60% 且 flex-wrap 默认 nowrap，flex 子项（按钮/下拉/
# 开关）又不收缩；窄屏（≤600px）时上游已让 .row.pref 换行堆叠（.who flex-basis:100%），
# 但 .val 仍卡在 60% 宽、不换行 → 隐私页「Find with a local model」开关、Masking rules
# 的 Add、关于页 Community 的 GitHub 按钮与 Version 的「Open the release page」按钮均被
# 裁出屏。这里统一放宽 .row.pref .val 满宽 + 换行（覆盖隐私页与关于页全部受影响行）。
# 幂等：带唯一标记，检测到已追加则跳过。
CSS_APPEND_MARK = b"/* magpie-mobile-pref-fixes */"
CSS_APPEND = (
    b"/* magpie-mobile-pref-fixes */"
    b"@media (max-width:600px){"
    b".row.pref .val{max-width:100%;flex-wrap:wrap;row-gap:8px}"
    b"}"
)

# 追加式移动端适配 2：设置页子导航（GENERAL/.../ABOUT）在窄屏换行成多行，上游
# .set-tabs 只有 row-gap:2px、按钮高 22px —— 行挨得太紧、点按区小易误触（与顶部
# 主导航 .seg 的 14px 间距观感不一致）。这里放宽行距/列距并加大点按高度。
# 仅 ≤600px 生效（桌面不换行，row-gap 无效，零影响）。幂等：唯一标记。
CSS_APPEND2_MARK = b"/* magpie-mobile-settabs-fixes */"
CSS_APPEND2 = (
    b"/* magpie-mobile-settabs-fixes */"
    b"@media (max-width:600px){"
    b".set-tabs{row-gap:10px;column-gap:6px}"
    b".set-tabs button{height:28px;padding:0 9px}"
    b"}"
)

# 追加式移动端适配 3：设置页顶部三行（brand 图标行 / Agents..Gateway 主导航 /
# General..About 子导航）在窄屏占用过高（合计 ~273px 才见到内容卡片）。
# 整体上移：压缩 header 上下留白、brand 最小高、seg 按钮高、set-tabs 行距与
# 按钮高、设置搜索框最小高。仅 ≤600px 生效；幂等：唯一标记。
CSS_APPEND3_MARK = b"/* magpie-mobile-topfix */"
CSS_APPEND3 = (
    b"/* magpie-mobile-topfix */"
    b"@media (max-width:600px){"
    b"body.web header.top{padding-top:2px;padding-bottom:4px}"
    b"body.web .top .brand{min-height:30px}"
    b"body.web .top #nav button{height:32px;min-height:32px;padding:0 10px}"
    b"#view-settings .set-head{margin-top:2px;margin-bottom:4px}"
    b".set-tabs{row-gap:6px}"
    b".set-tabs button{height:24px;padding:0 9px}"
    b"#view-settings .set-head input.sess-filter,#view-settings .set-head input.set-q{min-height:36px}"
    b"}"
)


def strip_prefix(path: str) -> str:
    # 两个前缀都剥：API 子路径 /app/magpie/gateway 必须先剥，再剥主入口 /app/magpie。
    for pre in (API_PREFIX, PREFIX):
        if path == pre:
            return "/"
        if path.startswith(pre + "/"):
            return path[len(pre):] or "/"
    return path


def is_gw_path(path: str) -> bool:
    if path in ("/v1", "/v1beta", "/mcp"):
        return True
    return any(path.startswith(r) for r in GW_ROUTES)


def read_key() -> str:
    try:
        with open(KEYFILE, "r") as f:
            return f.read().strip()
    except OSError:
        return ""


def rewrite_css(body: bytes) -> bytes:
    """CSS 移动端适配：对 text/css 响应做与二进制补丁同源的字符串替换。

    幂等：B 项的 new 以 old 为前缀（在 overflow 声明后追加 padding-right），
    若直接 replace，new 里的 old 前缀会被再次命中导致重复追加。故先还原
    new->old，再统一 old->new，保证多次执行结果不变。
    """
    for old, new in CSS_PATCHES:
        body = body.replace(new, old)
        body = body.replace(old, new)
    if CSS_APPEND_MARK not in body:
        body = body.rstrip() + b"\n" + CSS_APPEND
    if CSS_APPEND2_MARK not in body:
        body = body.rstrip() + b"\n" + CSS_APPEND2
    if CSS_APPEND3_MARK not in body:
        body = body.rstrip() + b"\n" + CSS_APPEND3
    return body


def rewrite_body(body: bytes, ctype: bytes) -> bytes:
    if not any(x in ctype.lower() for x in REWRITE_CT):
        return body
    if b"text/css" in ctype.lower():
        body = rewrite_css(body)
    for q in (b'"', b"'", b"`"):
        body = body.replace(q + b"/api/", q + P + b"/api/")
    body = body.replace(b'href="/', b'href="' + P + b'/')
    body = body.replace(b'src="/', b'src="' + P + b'/')
    body = body.replace(P + P, P)
    return body


def prefix_location(v: bytes) -> bytes:
    if v.startswith(b"/") and not v.startswith(b"//"):
        return P + v
    return v


def inject_key(pathq: str) -> str:
    """Add k=<key> to a GET that carries neither cookie nor key."""
    if "?" in pathq:
        path, qs = pathq.split("?", 1)
    else:
        path, qs = pathq, ""
    if "k=" in qs:
        return pathq
    key = read_key()
    if not key:
        return pathq
    qs = (qs + "&" if qs else "") + "k=" + key
    return path + "?" + qs


async def read_headers(reader):
    return await reader.readuntil(b"\r\n\r\n")


async def pipe(reader, writer):
    try:
        while True:
            data = await reader.read(65536)
            if not data:
                break
            writer.write(data)
            await writer.drain()
    except Exception:
        pass
    finally:
        try:
            writer.close()
        except Exception:
            pass


async def read_chunked(reader) -> bytes:
    """把一个 chunked 响应体整段解出来（用于需要改写的 HTML/JS/CSS）。"""
    out = bytearray()
    while True:
        line = await reader.readuntil(b"\r\n")
        size = int(line.strip().split(b";")[0] or b"0", 16)
        if size == 0:
            while True:
                t = await reader.readuntil(b"\r\n")
                if t == b"\r\n":
                    break
            return bytes(out)
        out += await reader.readexactly(size)
        await reader.readexactly(2)


async def relay_chunked(reader, writer):
    """原样转发 chunked 流，边到边发（SSE / 长响应）。"""
    while True:
        line = await reader.readuntil(b"\r\n")
        size = int(line.strip().split(b";")[0] or b"0", 16)
        writer.write(line)
        if size == 0:
            while True:
                t = await reader.readuntil(b"\r\n")
                writer.write(t)
                if t == b"\r\n":
                    break
            await writer.drain()
            return
        remaining = size + 2
        while remaining > 0:
            chunk = await reader.read(min(remaining, 65536))
            if not chunk:
                raise EOFError("chunked stream ended early")
            writer.write(chunk)
            remaining -= len(chunk)
            await writer.drain()


async def handle(client_r, client_w):
    upstream_w = None
    try:
        head = await read_headers(client_r)
        lines = head.split(b"\r\n")
        parts = lines[0].split(b" ", 2)
        if len(parts) != 3:
            client_w.write(b"HTTP/1.1 400 Bad Request\r\nContent-Length:0\r\n\r\n")
            await client_w.drain()
            return
        method, target, version = parts
        target_s = target.decode("latin1")
        if target_s.startswith("http://") or target_s.startswith("https://"):
            u = urlsplit(target_s)
            pathq = (u.path or "/") + (("?" + u.query) if u.query else "")
        else:
            pathq = target_s
        qs = ""
        if "?" in pathq:
            path, qs = pathq.split("?", 1)
            new_pathq = strip_prefix(path) + "?" + qs
        else:
            new_pathq = strip_prefix(pathq)
        path_only = new_pathq.split("?", 1)[0]
        raw_path = pathq.split("?", 1)[0]
        is_api = raw_path == API_PREFIX or raw_path.startswith(API_PREFIX + "/")
        if is_api and path_only == "/":
            # 说明页三个动作按钮 POST 到 /app/magpie/gateway/?do=xxx；
            # 带 do= 的 POST 必须透传给 index.cgi 执行动作，不能当静态页吞掉。
            if method.upper() == b"POST" and "do=" in qs:
                await serve_api_action(client_w, qs)
            else:
                await serve_api_page(client_w, "gw")
            return
        if is_api and path_only.rstrip("/") == "/api":
            await serve_api_page(client_w, "api")
            return
        port = GW_PORT if is_gw_path(path_only) else WEB_PORT
        cookie_l = b""
        out = [method + b" " + new_pathq.encode("latin1") + b" " + version]
        content_len = 0
        is_upgrade = False
        need_signin = method.upper() == b"GET" and port == WEB_PORT
        for line in lines[1:]:
            if not line:
                continue
            k = line.split(b":", 1)[0].lower()
            v = line.split(b":", 1)[1].strip() if b":" in line else b""
            if k == b"content-length":
                try:
                    content_len = int(v)
                except ValueError:
                    content_len = 0
                out.append(line)
            elif k == b"cookie":
                cookie_l = v.lower()
                out.append(line)
            elif k == b"upgrade":
                is_upgrade = True
                out.append(line)
            elif k == b"connection":
                if b"upgrade" in line.lower():
                    is_upgrade = True
                out.append(line)
            elif k == b"host":
                out.append(b"Host: " + UP.encode() + b":" + str(port).encode())
            elif k == b"origin" or k.startswith(b"sec-fetch-"):
                # magpie 新版(Go 重写)加了 webOwnPage 跨源保护：POST 写请求要求
                # Sec-Fetch-Site=same-origin 或 Origin 与 Host 同源。经飞牛统一网关时
                # Sec-Fetch-Site 被剥掉、Origin 仍是网关地址(5666)，而 Host 被改写成
                # 127.0.0.1:<port> → 二者不同源 → 403 "magpie's API answers its own
                # page only"。sidecar 只监听 unix socket、须先过飞牛登录态，丢弃这些
                # 跨源头不降低安全性；上游会把这当"非浏览器客户端"放行。
                continue
            elif k == b"accept-encoding":
                continue
            elif k in HOP:
                continue
            else:
                out.append(line)
        if need_signin and b"magpie_web_" not in cookie_l:
            new_pathq2 = inject_key(new_pathq)
            if new_pathq2 != new_pathq:
                out[0] = method + b" " + new_pathq2.encode("latin1") + b" " + version
        out += [b"X-Forwarded-Prefix: " + P, b"X-Forwarded-Proto: http", b"", b""]
        upstream_r, upstream_w = await asyncio.open_connection(UP, port)
        upstream_w.write(b"\r\n".join(out))
        if content_len:
            upstream_w.write(await client_r.readexactly(content_len))
        await upstream_w.drain()
        if is_upgrade:
            await asyncio.gather(pipe(client_r, upstream_w), pipe(upstream_r, client_w))
            return
        resp_head = await read_headers(upstream_r)
        rlines = resp_head.split(b"\r\n")
        status = rlines[0]
        headers = []
        clen = None
        ctype = b""
        te_chunked = False
        try:
            code = status.split(b" ", 2)[1]
        except IndexError:
            code = b""
        is_redirect = code[:3] in (b"301", b"302", b"303", b"307", b"308")
        for line in rlines[1:]:
            if not line:
                continue
            k = line.split(b":", 1)[0].lower()
            v = line.split(b":", 1)[1].strip() if b":" in line else b""
            if k == b"transfer-encoding" and b"chunked" in v.lower():
                te_chunked = True
            if k in DROP_RESP or k in HOP:
                continue
            if k == b"location" and port == WEB_PORT and is_redirect:
                v = prefix_location(v)
            if k == b"content-length":
                try:
                    clen = int(v)
                except ValueError:
                    clen = None
                continue
            if k == b"content-type":
                ctype = v
            headers.append(k + b": " + v)
        # 无 body 响应（204/304/HEAD）：上游 keep-alive 不关连接，读 body 会永久卡住。
        # 直接转发响应头（保留上游 ETag / Cache-Control），不读 body。
        if code[:3] in (b"204", b"304") or method.upper() == b"HEAD":
            headers.append(b"Connection: close")
            client_w.write(b"\r\n".join([status] + headers + [b"", b""]))
            await client_w.drain()
            return
        rewritable = port == WEB_PORT and any(x in ctype.lower() for x in REWRITE_CT)
        if te_chunked and not rewritable:
            # 流式透传（SSE / 无长度响应）：逐块转发，客户端不必等整包结束
            headers.append(b"Transfer-Encoding: chunked")
            headers.append(b"Connection: close")
            client_w.write(b"\r\n".join([status] + headers + [b"", b""]))
            await client_w.drain()
            await relay_chunked(upstream_r, client_w)
            return
        if te_chunked:
            body = await read_chunked(upstream_r)
        elif clen is not None:
            body = await upstream_r.readexactly(clen)
        else:
            chunks = []
            while True:
                data = await upstream_r.read(65536)
                if not data:
                    break
                chunks.append(data)
            body = b"".join(chunks)
        rewritten = False
        if rewritable:
            body = rewrite_body(body, ctype)
            rewritten = True
        if rewritten:
            # 静态资源（CSS/JS）带 ?v=hash 内容寻址版本号：URL 里 hash 不变则内容不变，
            # 升级换 hash 即换 URL。故可用 immutable 永久缓存，浏览器首次下载后从本地
            # 缓存直读（0 网络请求），避免 no-cache 每次打开都发条件请求、十几个资源
            # 十几个往返造成的卡顿。重写是确定性的，缓存「重写后」内容依然正确。
            # HTML 含签入/动态内容，保持 no-store。
            headers = [h for h in headers if not h.lower().startswith(b"cache-control:")]
            if b"text/css" in ctype.lower() or b"javascript" in ctype.lower():
                headers.append(b"Cache-Control: public, max-age=31536000, immutable")
            else:
                headers.append(b"Cache-Control: no-store")
        headers.append(b"Content-Length: " + str(len(body)).encode())
        headers.append(b"Connection: close")
        client_w.write(b"\r\n".join([status] + headers + [b"", b""]) + body)
        await client_w.drain()
    except Exception as e:
        try:
            msg = (str(e) or "proxy error").encode()
            client_w.write(b"HTTP/1.1 502 Bad Gateway\r\nContent-Type:text/plain\r\n"
                           b"Content-Length:" + str(len(msg)).encode() + b"\r\n\r\n" + msg)
            await client_w.drain()
        except Exception:
            pass
    finally:
        try:
            client_w.close()
        except Exception:
            pass
        if upstream_w:
            try:
                upstream_w.close()
            except Exception:
                pass


async def serve_api_action(writer, qs: str):
    """说明页三个动作按钮（do=update/auto-on/auto-off）经统一网关透传给 index.cgi。
    index.cgi 执行动作后回 303 See Other 跳回说明页，这里把它的状态行/头/体原样回传。"""
    env = dict(os.environ)
    env["REQUEST_METHOD"] = "POST"
    env["QUERY_STRING"] = qs
    env["PATH_INFO"] = "/gw/"
    body = b""
    status = b"HTTP/1.1 303 See Other"
    headers = b""
    try:
        proc = await asyncio.create_subprocess_exec(
            API_CGI, env=env,
            stdin=asyncio.subprocess.DEVNULL,
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.DEVNULL,
        )
        out, _ = await asyncio.wait_for(proc.communicate(), timeout=60)
        head, sep, rest = out.partition(b"\r\n\r\n")
        if not sep:
            head, sep, rest = out.partition(b"\n\n")
        if sep:
            hl = head.replace(b"\r\n", b"\n").split(b"\n")
            if hl and hl[0].startswith(b"Status:"):
                status = b"HTTP/1.1 " + hl[0].split(b":", 1)[1].strip()
            keep = []
            for ln in hl[1:]:
                low = ln.lower()
                if low.startswith(b"location:"):
                    # index.cgi 回的是 CGI 内部路径，浏览器经网关访问会 404；
                    # 改写成统一网关前缀，并保留说明页锚点（若有）。
                    loc = ln.split(b":", 1)[1].strip()
                    loc = loc.replace(b"/cgi/ThirdParty/magpie/index.cgi/gw/",
                                      (API_PREFIX + "/").encode())
                    keep.append(b"Location: " + loc)
                elif low.startswith(b"cache-control:"):
                    keep.append(ln)
            headers = b"\r\n".join(keep)
            body = rest
        else:
            body = out
    except Exception:
        body = b""
    if headers:
        headers += b"\r\n"
    resp = (status + b"\r\n" + headers +
            b"Content-Length: " + str(len(body)).encode() + b"\r\n"
            b"Connection: close\r\n\r\n" + body)
    try:
        writer.write(resp)
        await writer.drain()
    finally:
        writer.close()


async def serve_api_page(writer, which: str):
    """/app/magpie-api/ 说明页/接口清单：复用现成 index.cgi，页内旧链接改写为短前缀。
    异步执行子进程，不阻塞事件循环。"""
    import html as _html
    env = dict(os.environ)
    env["PATH_INFO"] = "/api/" if which == "api" else "/gw/"
    body = b""
    try:
        proc = await asyncio.create_subprocess_exec(
            API_CGI, env=env,
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.DEVNULL,
        )
        out, _ = await asyncio.wait_for(proc.communicate(), timeout=30)
        body = out.partition(b"\n\n")[2] or out
    except Exception:
        body = b""
    if not body or b"<!doctype html" not in body.lower():
        body = ("<!doctype html><html lang=zh-CN><meta charset=utf-8>"
                "<title>Magpie API 网关</title><body style='font:14px system-ui;padding:2rem'>"
                "<h2>Magpie API 网关</h2><p>说明页暂不可用，请稍后重试。</p>"
                "<p>网关端点：<code>" + API_PREFIX + "/v1/</code></p></body></html>").encode("utf-8")
    body = body.replace(b"/app/magpie/v1", (API_PREFIX + "/v1").encode())
    body = body.replace(b"/cgi/ThirdParty/magpie/index.cgi/api", (API_PREFIX + "/api").encode())
    body = body.replace(b"/cgi/ThirdParty/magpie/index.cgi/gw/", (API_PREFIX + "/").encode())
    head = (b"HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=utf-8\r\n"
            b"Cache-Control: no-store\r\nContent-Length: " + str(len(body)).encode()
            + b"\r\nConnection: close\r\n\r\n")
    try:
        writer.write(head + body)
        await writer.drain()
    finally:
        writer.close()


async def main():
    try:
        os.unlink(SOCK)
    except FileNotFoundError:
        pass
    d = os.path.dirname(SOCK)
    if d:
        os.makedirs(d, exist_ok=True)
    server = await asyncio.start_unix_server(handle, SOCK)
    os.chmod(SOCK, 0o777)
    print("magpie gateway proxy listening on %s web=%d gw=%d prefix=%s"
          % (SOCK, WEB_PORT, GW_PORT, PREFIX), flush=True)
    async with server:
        await server.serve_forever()


if __name__ == "__main__":
    asyncio.run(main())

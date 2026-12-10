# Magpie 飞牛 FPK（原生二进制）

AI 模型统一网关，上游 [yetone/magpie](https://github.com/yetone/magpie)（本包 = 上游 **v0.1.1292** 的 `magpie-cli-linux-amd64` 静态二进制，SHA256 `339a5498…` 与 GitHub release asset digest 一致）。

单进程同时提供：
- **网关**（默认 `36141`，OpenAI/Anthropic 兼容端点，多供应商路由组/回退/按密钥限流/用量统计）
- **Web 控制台**（默认 `36140`，`?k=<web-key>` 访问，400 天签入）

## 产物

| 文件 | SHA256 |
| --- | --- |
| `dist/magpie-1.0.0-fnos-amd64.fpk` | `806c4d91406adf2a7104b7220a88e1bf49cf7f483dccf360dcd14087a698a7f4` |

## 装机后位置（真机实测）

- 载荷：`/vol1/@appcenter/magpie/{bin,ui,config}`；入口 `/var/apps/magpie/target`
- 数据（@appvar）：`/vol1/@appdata/magpie/`
  - `web-key`（0600）— Web 控制台访问密钥
  - `gateway-keys/NAS.txt`（0600）— 安装时离线预生成的默认网关密钥
  - `data/config/magpie/` — 状态真源（provider/密钥/用量，XDG_CONFIG_HOME）
  - `ports.conf` 在 `etc/`（`WEB_PORT=36140` / `GW_PORT=36141`，改后 `appcenter-cli restart magpie` 生效）
- 日志：`magpie.log`（服务）、`main.log`（生命周期）

## 客户端接入

```
base_url : http://<NAS_IP>:36141/v1
api_key  : <gateway-keys/NAS.txt 内容>
model    : <provider>/<model>   如 testpool/gpt-4o-mini
```

Anthropic 形态：`http://<NAS_IP>:36141/v1/messages`。

## 关键设计

- **入口 = CGI 302**（`/cgi/ThirdParty/magpie/index.cgi/`）：静态 `.url` 入口无法携带安装期生成的 web-key，故走 CGI 注入 `?k=`；服务未运行时 CGI 自动调 `main start` 拉起（iStoreOS 同款自愈入口）。
- **fnpack 1.2.3 要求 7 个 cmd 脚本全齐**（install/uninstall/upgrade 的 init+callback + config init/callback），缺任一直接拒包。
- **install_callback 时二进制尚未就位** → 网关密钥预生成失败属预期，`main start` 首次就绪后自愈补建（已实测走的就是这条路径）。
- 状态在 `XDG_CONFIG_HOME`（`data/config`），不是 data/share——CLI 与 serve 必须用同一套 XDG。
- `run-as=package`、`checkport=false`、`ctl_stop=true`、`service_port=36140`。
- 订阅账号（Copilot / WorkBuddy / Qoder / Gemini CLI / Antigravity 等）默认开启：magpie 会读取本机 agent 的登录态作为「订阅提供商」提供，可在控制台 **设置 → 隐私** 或 `magpie accounts discovery off` 关闭。
- 早前版本用 `MAGPIE_NO_ACCOUNTS=1` 强制关闭该功能（且会覆盖已保存的设置，表现为控制台永远提示「subscription accounts are off」），1.1.7 起已移除。

## 已知边界

- 网关在配置了 provider 后**无 key 请求也会被转发**（上游设计：key 用于限额/归属而非鉴权门）；与其他池端点一样按"仅内网可信"处理，要硬鉴权需网络层限制。
- 主资产 `magpie-linux-amd64`（Wails GUI 版）依赖 libwebkit2gtk-4.1，**不能**上 NAS；本包用 `magpie-cli-linux-amd64`（静态、含完整 serve/web/CLI）。
- 卸载不删数据；彻底清除：`appcenter-cli uninstall magpie` 后删 `/vol1/@appdata/magpie`。
- Web UI 的 Agents/Sessions/Library/Plugins 面板面向本机 agent 场景，NAS 上无实际用途，忽略即可（会探测到 Zed 等残留）。

> **版本更新策略**：上游 magpie 发版极频繁，本包不做逐版跟随打包；设备端 `autoupdate.sh`（systemd timer 每日 00:28）会从官方源自更新二进制并做失败自动回滚。重装本包可能把二进制回退到打包时版本，之后由自更新机制自行追新，无需重打包。

## 构建

```
fnpack build -d .        # 缓存版 1.2.3（/vol1/@appconf/com.dustinky.qwenpaw/.cache/fn-fpk-builder-skill/fnpack/1.2.3/linux-amd64/fnpack）
python3 skills/fn-fpk-builder-skill/scripts/fpk.py inspect magpie.fpk
```

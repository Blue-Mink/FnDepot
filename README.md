<div align="center">

![FnDepot](https://img.shields.io/badge/FnDepot-应用源-blue?style=for-the-badge)
![fnOS](https://img.shields.io/badge/fnOS-NAS-green?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)

# 🚀 FnDepot 第三方应用源

**由 [Blue-Mink](https://github.com/Blue-Mink) 维护的飞牛 fnOS 第三方应用源**

[![GitHub stars](https://img.shields.io/github/stars/Blue-Mink/FnDepot?style=social)](https://github.com/Blue-Mink/FnDepot)
[![GitHub forks](https://img.shields.io/github/forks/Blue-Mink/FnDepot?style=social)](https://github.com/Blue-Mink/FnDepot)
[![GitHub issues](https://img.shields.io/github/issues/Blue-Mink/FnDepot)](https://github.com/Blue-Mink/FnDepot/issues)

[🔗 添加本源](https://github.com/Blue-Mink/FnDepot) · [📖 使用文档](https://github.com/EWEDLCM/FnDepot) · [🐛 问题反馈](https://github.com/Blue-Mink/FnDepot/issues) · [📜 社区应用规范](https://github.com/Blue-Mink/moo/blob/main/docs/COMMUNITY-APP-STANDARDS.md)

</div>

---

## 📦 应用列表

### 📻 全球电台 (global-radio)

基于 Vue 3 + Vite 的在线电台应用，支持全球电台搜索、播放、收藏、历史记录、主题切换与多国语言。已打通飞牛音乐（热门/流派/标签/国家歌单同步进音乐，47 个分类语义图标），与「飞牛音源扩展」链式共存，支持端口直连与飞牛统一网关双入口。

<br/>

<div align="center">

[![global-radio](https://img.shields.io/badge/global--radio-v1.5.4-purple?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-fnOS%20x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [moli-xia](https://github.com/moli-xia) |
| 📁 **原项目** | [global-radio](https://github.com/moli-xia/global-radio) |
| 📥 **安装方式** | 在飞牛 FnDepot 直接添加本源，客户端中搜索「全球电台」即可安装 |
| 🏷️ **版本** | v1.5.4（打通飞牛音乐 + 47 分类语义图标 + 音源扩展链式共存 + 安装/卸载向导 + 稳定性修复） |

---

### 📻 世界之声 (fnradio)

Go 单二进制原生在线电台应用（无 Docker、无 Python 依赖，前端内嵌），支持搜索、播放、收藏、历史、主题与多语言。已打通飞牛音乐：电台同步进「歌单」，流派/标签/国家/年代/语言/中国电台分组一应俱全，登录飞牛即可收听直播流；与「飞牛音源扩展」链式共存，端口 32610 可与「全球电台」同机安装。

<br/>

<div align="center">

[![fnradio](https://img.shields.io/badge/fnradio-v0.0.65-green?style=flat-square)](https://github.com/Blue-Mink/fnradio) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **打包维护** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | [fnradio](https://github.com/Blue-Mink/fnradio) |
| 📥 **安装方式** | 在飞牛 FnDepot 直接添加本源，客户端中搜索「世界之声」即可安装 |
| 🏷️ **版本** | v0.0.65（全高清翠绿青柠图标 + 设置页留白修复 + 港澳台归属中国电台 + 32 极简台标） |
| 🌐 **服务端口** | 32610（可与「全球电台」32678 同机共存） |
| 📖 **详细说明** | [世界之声 README](https://github.com/Blue-Mink/fnradio#readme) |

---

### 🔑 KMS Activator

基于 vlmcsd 的局域网 KMS 激活服务，为 Windows / Windows Server / Office 提供批量激活：直接监听标准端口 1688，客户端 `slmgr /skms <NAS IP>` 无需带端口；网页启停与应用中心状态同步，内置 GVLK 密钥表与分步激活指引，支持浅色 / 深色 / 跟随系统主题；图标全槽位高清化。

<br/>

<div align="center">

[![KMS](https://img.shields.io/badge/KMS--Activator-v1.1.16-red?style=flat-square)](https://github.com/Blue-Mink/FnDepot/releases/tag/kms-activator-v1.1.16) [![Platform](https://img.shields.io/badge/Platform-x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **打包维护** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | vlmcsd（原上游 `SystemInflux/vlmcsd` 已下架，可参考分支 [kkkgo/vlmcsd](https://github.com/kkkgo/vlmcsd)） |
| 📥 **安装方式** | 下载 [KmsActivator-1.1.16-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/kms-activator-v1.1.16/KmsActivator-1.1.16-fnos-amd64.fpk) ([sha256](https://github.com/Blue-Mink/FnDepot/releases/download/kms-activator-v1.1.16/KmsActivator-1.1.16-fnos-amd64.fpk.sha256)) 在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v1.1.16（v1.0.x 已废弃：1688→11688 转发在非 root 下必然失败；现托管 HEU 客户端 v23/v65 双版本） |
| 🌐 **服务端口** | 1688（KMS 标准端口，仅 x86_64） |
| 📖 **详细说明** | [kms-activator/README.md](kms-activator/README.md) |

---

### 🗺️ TREK

TREK 是一款自托管旅行规划工具，基于 [liketrek/TREK](https://github.com/liketrek/TREK) 构建。此版本为 Docker Web FPK，已在 fnOS 备用机完成安装、HTTP 登录、应用中心启停、端口修改与卸载重装链路验证。

<br/>

<div align="center">

[![TREK](https://img.shields.io/badge/TREK-v4.1.1-blue?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-fnOS%20x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [liketrek](https://github.com/liketrek) |
| 📁 **原项目** | [liketrek/TREK](https://github.com/liketrek/TREK) |
| 📥 **安装方式** | 下载 [com.trek.app-4.1.1-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/trek-v4.1.1/com.trek.app-4.1.1-fnos-amd64.fpk) 在 fnOS 应用中心手动安装，或在飞牛 FnDepot 中添加本源后搜索「TREK」安装 |
| 🏷️ **版本** | v4.1.1 |
| 🌐 **默认端口** | 32679（HTTP） |
| 🔑 **默认账号** | admin@trek.local / Admin12345（登录后请立即修改密码） |
| ✅ **验证状态** | 已验证安装、HTTP 登录、应用中心启动/停止传递 Docker、端口 32679↔32680 配置链路 |
| 📖 **详细说明** | [trek/README.md](trek/README.md) |

---

### 🏠 冬瓜HAOS (dongguaha)

在 x86 fnOS 系统中创建冬瓜HAOS虚拟机，KVM 硬件加速原生性能。内置「IP 寻踪」与桌面双图标（冬瓜HAOS 管理后台 / Home Assistant Web UI），固定入口一键直达、自动跟随虚拟机 IP 变化；管理后台自带去横幅反代，面板里的 HA 登录页 / TTYD 按钮也会自动指向虚拟机真实地址。安装秒回、后台推进并可断点续跑，入口页可一键开机、拿不到 IP 时能经串口自救。首启 Web 页面需 15~40 分钟就绪属正常。

<br/>

<div align="center">

[![冬瓜HAOS](https://img.shields.io/badge/冬瓜HAOS-v18.2.7-green?style=flat-square)](https://github.com/Blue-Mink/fnos-vm-dongguaha/releases/tag/v18.2.7) [![Platform](https://img.shields.io/badge/Platform-fnOS%20x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | [fnos-vm-dongguaha](https://github.com/Blue-Mink/fnos-vm-dongguaha) |
| 📥 **安装方式** | 下载 [com.dongguaha.vm-18.2.7-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/v18.2.7/com.dongguaha.vm-18.2.7-fnos-amd64.fpk) ([sha256](https://github.com/Blue-Mink/FnDepot/releases/download/v18.2.7/com.dongguaha.vm-18.2.7-fnos-amd64.fpk.sha256)) 在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v18.2.7 |
| 📦 **可选系统版本** | 冬瓜HAOS 18.2 / 18.1 / 18.0 / 17.3.1（官方 CDN，换版本自动留档旧磁盘） |
| 🌐 **入口端口** | 36123（寻踪跳转）· 36124（管理后台反代） |
| 📱 **手机端** | [Android APK](https://github.com/Blue-Mink/fnos-vm-dongguaha/releases/download/v18.2/Home-Assistant.apk) · [Google Play](https://play.google.com/store/apps/details?id=io.homeassistant.companion.android) · [iOS](https://apps.apple.com/cn/app/home-assistant/id1099568401) |

---

### 🎨 呆呆面板 (daidai-panel)

基于青龙面板二次开发的轻量级定时脚本管理面板。支持 Python、Node.js、Shell、TypeScript、Go 等多语言脚本，内置 18 种消息推送渠道、订阅管理、环境变量、依赖管理、Open API 等功能。一些脚本 https://www.xiaoxin03.top/

<br/>

<div align="center">

[![daidai-panel](https://img.shields.io/badge/daidai--panel-v3.2.6-red?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [linzixuanzz](https://github.com/linzixuanzz) |
| 📁 **原项目** | [daidai-panel](https://github.com/linzixuanzz/daidai-panel) |
| 📥 **安装方式** | 下载 [daidai-panel-v3.2.6.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/v3.2.6/daidai-panel-v3.2.6.fpk) 在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v3.2.6（同步原作者 2026-09-08 最新版） |
| 🌐 **脚本资源** | https://www.xiaoxin03.top/ |

---

### 🧠 New API (new-api)

新一代大模型网关与 AI 资产管理系统，聚合多模型供应商，提供 OpenAI 兼容接口、智能路由、权限管理、用量统计与成本核算。

<br/>

<div align="center">

[![new-api](https://img.shields.io/badge/new--api-v1.0.0--rc.52-blue?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [QuantumNous](https://github.com/QuantumNous) |
| 📁 **原项目** | [new-api](https://github.com/QuantumNous/new-api) |
| 📥 **安装方式** | 在飞牛 FnDepot 添加本源，或下载 Release 中的 `.fpk` 手动安装 |
| 🏷️ **版本** | v1.0.0-rc.52 |
| 🌐 **默认端口** | 33000 |

---

### 🌩️ DockFlare

自托管 Cloudflare Tunnel 管理平台——给 Docker 容器打上 `dockflare.*` 标签，自动创建 DNS 记录、隧道 ingress 规则与 Zero Trust Access 策略，一站式管理 Cloudflare Tunnel / DNS / Access / Workers / R2 / Email Routing。

<br/>

<div align="center">

[![DockFlare](https://img.shields.io/badge/DockFlare-v3.1.3-orange?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [ChrispyBacon-dev](https://github.com/ChrispyBacon-dev) |
| 📁 **原项目** | [DockFlare](https://github.com/ChrispyBacon-dev/DockFlare) |
| 📥 **安装方式** | 下载 [dockflare-v3.1.3-fnos-all.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/v3.1.3/dockflare-v3.1.3-fnos-all.fpk) 在 fnOS 应用中心手动安装，安装时可选端口（默认32671） |
| 🏷️ **版本** | v3.1.3（同步原作者最新版） |

---

### 🐶 Dog-dev

飞牛 fnOS 的 GitHub / Docker 加速应用（基于 GitHub++ 深度定制）：智能测速自动选择最优加速通道，Docker 拉取加速依赖 kspeeder 应用（自动探测其安装与运行状态，端口跟随其自身配置），支持镜像反代、DNS 优选 hosts 加速、HTTPS 网页加速与 Docker 镜像拉取加速，内置 iOS 风格 Web 控制台，默认不影响正常联网。

<br/>

<div align="center">

[![Dog-dev](https://img.shields.io/badge/Dog--dev-v1.3.16-blue?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [MisiteQ](https://github.com/MisiteQ) |
| 📁 **原项目** | [github-plus-plus](https://github.com/MisiteQ/github-plus-plus) |
| 📥 **安装方式** | 下载 [dog-dev_1.3.16_x86.fpk](https://github.com/Blue-Mink/dog-dev/releases/download/v1.3.16/dog-dev_1.3.16_x86.fpk)（x86）或 [dog-dev_1.3.16_arm.fpk](https://github.com/Blue-Mink/dog-dev/releases/download/v1.3.16/dog-dev_1.3.16_arm.fpk)（arm64）在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v1.3.16 |
| 🌐 **默认端口** | 代理 37710 / 控制台 37717 |
| 📖 **详细说明** | [dog-dev/README.md](dog-dev/README.md) |

---

### 🚀 KSpeeder

Docker 镜像加速管理工具，支持多源镜像缓存、加速规则管理、流量统计与自动清理，帮助提升容器镜像拉取速度。基于 kspeeder/docker_kspeeder 项目打包，适配飞牛 fnOS 应用中心。

<br/>

<div align="center">

[![KSpeeder](https://img.shields.io/badge/KSpeeder-v0.9.2-blue?style=flat-square)](https://github.com/Blue-Mink/FnDepot) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [kspeeder](https://github.com/kspeeder) |
| 📁 **原项目** | [docker_kspeeder](https://github.com/kspeeder/docker_kspeeder) |
| 📥 **安装方式** | 下载 [kspeeder-0.9.2-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/v0.9.2/kspeeder-0.9.2-fnos-amd64.fpk)（x86_64）或 [kspeeder-0.9.2-fnos-arm64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/v0.9.2/kspeeder-0.9.2-fnos-arm64.fpk)（ARM64）在 fnOS 应用中心手动安装，安装/应用设置中可修改管理端口与镜像代理端口 |
| 🏷️ **版本** | v0.9.2（x86_64 / ARM64 双架构） |
| 🌐 **默认端口** | 管理界面 5003 / 镜像代理 5443 |
| 📖 **详细说明** | [kspeeder/README.md](kspeeder/README.md) |

---

### 🛜 iStoreOS (istoreos)

在 x86 fnOS 上以虚拟机运行 [iStoreOS](https://www.istoreos.com/)（基于 OpenWrt）：向导三选一官方版本（25.12.5/24.10.8/22.03.7），下载即 SHA256 强校验；自动网络预置融入现有局域网（DHCP 客户端、不与主路由抢 DHCP）；内置「IP 寻踪」固定入口（36125）与桌面图标自动跟随虚拟机 IP 变化；安装秒回、后台进度可查、失败可续跑；与应用中心停用/启用真正联动，无 IP 时还能经虚拟机串口自救。

<br/>

<div align="center">

[![iStoreOS](https://img.shields.io/badge/istoreos--fnos-v1.1.10-green?style=flat-square)](https://github.com/Blue-Mink/fnos-vm-istoreos/releases/tag/v1.1.10) [![Platform](https://img.shields.io/badge/Platform-fnOS%20x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **打包维护** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | [fnos-vm-istoreos](https://github.com/Blue-Mink/fnos-vm-istoreos) · [iStoreOS 上游](https://www.istoreos.com/) |
| 📥 **安装方式** | 下载 [com.istoreos.vm-1.1.10-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/istoreos-v1.1.10/com.istoreos.vm-1.1.10-fnos-amd64.fpk) ([sha256](https://github.com/Blue-Mink/FnDepot/releases/download/istoreos-v1.1.10/com.istoreos.vm-1.1.10-fnos-amd64.fpk.sha256)) 在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v1.1.10（可选 iStoreOS 25.12.5 / 24.10.8 / 22.03.7） |
| 🌐 **入口端口** | 36125（IP 寻踪入口，自动跳转虚拟机管理后台） |
| 📖 **详细说明** | [istoreos/README.md](istoreos/README.md) |

---

### 🛒 FnDepot

飞牛 fnOS 第三方应用商店 FnDepot 的官方客户端（作者 EWEDL，也是本仓库索引规范的定义方）：应用浏览、下载、安装与管理，支持官方源与 FnDepot V1/V2 外部源、GitHub 加速代理，已适配 fnOS 1.2.05+ 安装包签名校验（未签名包确认后可装可更新）。0.9.1 为 `platform=all` 双架构完整包（amd64 + arm64，载荷与官方 0.9.1 字节一致，fnOS 开发者证书签名），入口走飞牛统一网关 `/app/fndepot`。

<br/>

<div align="center">

[![FnDepot](https://img.shields.io/badge/FnDepot-v0.9.1-green?style=flat-square)](https://github.com/Blue-Mink/FnDepot/releases/tag/fndepot-v0.9.1) [![Platform](https://img.shields.io/badge/Platform-all-blue?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [EWEDL](https://club.fnnas.com/home.php?mod=space&uid=5411) |
| 📁 **原项目** | [EWEDLCM/FnDepot](https://github.com/EWEDLCM/FnDepot) |
| 📥 **安装方式** | 下载 [fndepot_v0.9.1.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/fndepot-v0.9.1/fndepot_v0.9.1.fpk)（[sha256](https://github.com/Blue-Mink/FnDepot/releases/download/fndepot-v0.9.1/fndepot_v0.9.1.fpk.sha256)，amd64 + arm64 双架构）在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v0.9.1（platform=all 双架构完整包，载荷与官方字节一致 + 开发者证书签名） |
| 🌐 **入口** | 统一网关 `/app/fndepot`（应用以 unix socket 运行，不占 TCP 端口） |
| 📖 **详细说明** | [fndepot/README.md](fndepot/README.md) |

---

### ⚡ Ryzen 功耗控制 (ryzen-power-control)

AMD Ryzen APU 功耗监控与功耗限制控制：读取功耗墙（STAPM / PPT Fast / PPT Slow）、实时功耗与温度，设置或恢复功耗限制（写入后回读校验），支持 30 / 60 / 120 秒全核负载测试（温度到阈值自动停止），ryzen_smu 驱动自动编译修复。本仓库收录上游官方 Release 原包（未重打包、字节未改）与完整源码快照。

<br/>

<div align="center">

[![Ryzen 功耗控制](https://img.shields.io/badge/Ryzen--Power--Control-v1.0.9-brightgreen?style=flat-square)](https://github.com/Blue-Mink/FnDepot/releases/tag/ryzen-power-control-v1.0.9) [![Platform](https://img.shields.io/badge/Platform-x86__64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [LANMIN-X](https://github.com/LANMIN-X) |
| 📁 **原项目** | [RyzenAdj-for-fnOS](https://github.com/LANMIN-X/RyzenAdj-for-fnOS) |
| 📥 **安装方式** | 在飞牛 FnDepot 直接添加本源，客户端中搜索「Ryzen 功耗控制」即可安装 |
| 🏷️ **版本** | v1.0.9（上游官方 FPK + 源码快照，要求 fnOS ≥ 1.1.3100） |
| 🌐 **运行方式** | 桌面应用（root，`/dev/mem` + ryzen_smu），不占端口 |
| 📖 **详细说明** | [ryzen-power-control/README.md](ryzen-power-control/README.md) |

---

### 🐮 Moo 应用商店 (moo)

飞牛 NAS 上的第三方应用中心：聚合应用浏览 / 安装 / 更新 / 下载；三源同步（官方应用中心 / FnDepot / fnos-apps）与 13 领域智能归类；30+ 事件 × 7 渠道通知推送；GitHub 加速与应用内自更新。本仓库收录自研官方 Release 原包（x86 / arm），完整源码见 [moo](https://github.com/Blue-Mink/moo)（MIT）。

<br/>

<div align="center">

[![Moo](https://img.shields.io/badge/Moo-v0.6.579-blue?style=flat-square)](https://github.com/Blue-Mink/moo/releases/tag/v0.6.579) [![Platform](https://img.shields.io/badge/Platform-x86__64%2Farm64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **开发者** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **项目** | [moo](https://github.com/Blue-Mink/moo)（开源，MIT 许可） |
| 📥 **安装方式** | 在飞牛 FnDepot 直接添加本源，客户端中搜索「Moo」即可安装 |
| 🏷️ **版本** | v0.6.579（x86 / arm） |
| 🌐 **入口** | 面板网关 `/app/moo/`（调试端口 38100） |
| 📖 **详细说明** | [moo/README.md](moo/README.md) |

---

### 🐦 Magpie

AI 模型统一网关：把多家模型供应商收进一个 OpenAI 兼容端点，支持路由组与故障回退、按调用密钥限定可用模型、用量统计；单进程同时提供网关与浏览器控制台，桌面双入口（控制台 / API 说明页）并接入飞牛统一网关 `/app/magpie/`。基于上游 [yetone/magpie](https://github.com/yetone/magpie) 打包。

<br/>

<div align="center">

[![Magpie](https://img.shields.io/badge/Magpie-v1.1.30-blue?style=flat-square)](https://github.com/Blue-Mink/FnDepot/releases/tag/magpie-v1.1.30) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **打包维护** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | [yetone/magpie](https://github.com/yetone/magpie)（二进制发布在 [magpie-releases](https://github.com/yetone/magpie-releases)） |
| 📥 **安装方式** | 下载 [magpie-1.1.30-fnos-amd64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/magpie-v1.1.30/magpie-1.1.30-fnos-amd64.fpk)（x86）或 [magpie-1.1.30-fnos-arm64.fpk](https://github.com/Blue-Mink/FnDepot/releases/download/magpie-v1.1.30/magpie-1.1.30-fnos-arm64.fpk)（arm64）在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v1.1.30（同步上游 v0.1.5425） |
| 🌐 **服务端口** | 36140（控制台） / 36141（网关 API），另有统一网关 `/app/magpie/` |
| 📖 **详细说明** | [magpie/README.md](magpie/README.md) |

---


---

### 🛠️ Moo Mate (moo-mate)

Moo 的伴侣工具：粘贴第三方 GitHub 仓库链接，自动发现其中的飞牛应用并生成 moo.json 索引，本机托管、一键加源到 Moo（无需上传 GitHub）；支持仓库目录形态、图标自动补齐、应用日志与数据备份 / 恢复，GitHub Token 自动复用 Moo 的设置。

<br/>

<div align="center">

[![Moo Mate](https://img.shields.io/badge/Moo%20Mate-v0.2.77-blue?style=flat-square)](https://github.com/Blue-Mink/moo/releases/tag/mate-v0.2.77) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **开发者** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **项目** | [moo](https://github.com/Blue-Mink/moo)（`cmd/moo-mate`，MIT 许可） |
| 📥 **安装方式** | 在 FnDepot 添加本源后搜索「Moo Mate」；或直接下载 [x86](https://github.com/Blue-Mink/moo/releases/download/mate-v0.2.77/moo-mate_0.2.77_x86.fpk) / [arm64](https://github.com/Blue-Mink/moo/releases/download/mate-v0.2.77/moo-mate_0.2.77_arm.fpk)（附 `.sha256` 校验）手动安装 |
| 🏷️ **版本** | v0.2.77（x86 / arm） |
| 🌐 **入口** | 面板网关 `/app/moo-mate/`（本机回环端口 38108） |
| 📖 **详细说明** | [moo-mate/README.md](moo-mate/README.md) |

---

### 🛠️ GoSvg (gosvg)

纯 Go 实现的轻量级 SVG 子集渲染命令行工具集，零 cgo、像素级对齐 cairosvg；把 SVG 渲染为 PNG/JPEG，覆盖圆形国旗、Lucide 线条图标与带文字图标，打包为 fnOS 应用（纯 CLI，通过 SSH 调用）。

<br/>

<div align="center">

[![GoSvg](https://img.shields.io/badge/GoSvg-v0.5.0-blue?style=flat-square)](https://github.com/Blue-Mink/gosvg) [![Platform](https://img.shields.io/badge/Platform-x86__64%20%7C%20ARM64-lightgrey?style=flat-square)](#)

</div>

<br/>

| 项目 | 信息 |
| :--- | :--- |
| 👨‍💻 **原作者** | [Blue-Mink](https://github.com/Blue-Mink) |
| 📁 **原项目** | [Blue-Mink/gosvg](https://github.com/Blue-Mink/gosvg) |
| 📥 **安装方式** | 下载 [gosvg-0.5.0-fnos-amd64.fpk](https://github.com/Blue-Mink/gosvg/releases/download/v0.5.0/gosvg-0.5.0-fnos-amd64.fpk)（x86_64）或 [gosvg-0.5.0-fnos-arm64.fpk](https://github.com/Blue-Mink/gosvg/releases/download/v0.5.0/gosvg-0.5.0-fnos-arm64.fpk)（ARM64）在 fnOS 应用中心手动安装 |
| 🏷️ **版本** | v0.5.0（x86_64 / ARM64 双架构） |
| 🌐 **访问方式** | 纯 CLI，SSH 调用（无 Web 端口） |
| 📖 **详细说明** | [gosvg/README.md](gosvg/README.md) |

---

## 📄 许可证

本项目遵循 [MIT License](LICENSE) 许可证。

上述许可覆盖本仓库自研的内容：FPK 打包脚本与构建流程、应用配置与文档。各第三方应用及其源码镜像（如 `daidai-panel/source/`）的版权归各自原作者所有，遵循其原始许可，详见对应目录内的 `LICENSE`。

---

## 🙏 致谢

- [FnDepot 外部应用源 V2 编写说明](https://github.com/EWEDLCM/FnDepot)（本仓库 `fnpack.json` 即按 V2 协议生成）
- [FnDepot 商店客户端（EWEDL）](https://github.com/EWEDLCM/FnDepot)
- [飞牛 fnOS](https://www.fnnas.com/)

---

<div align="center">

**⭐ 如果这个仓库对你有帮助，请给个 Star！** ⭐

Made with ❤️ by [Blue-Mink](https://github.com/Blue-Mink)

</div>


# KSpeeder for fnOS

KSpeeder 是一款 Docker 镜像加速管理工具，支持多源镜像缓存、加速规则管理、流量统计与自动清理，帮助提升容器镜像拉取速度。

本目录提供适配飞牛 fnOS 应用中心的 KSpeeder FPK 打包版本，基于 [kspeeder/docker_kspeeder](https://github.com/kspeeder/docker_kspeeder) 与 iStoreEnhance v0.9.2 引擎构建，并使用官方 fnpack 默认签名（包内含 META-INF/signature.json）。

## 功能特点

- Docker 镜像加速管理 Web UI
- Docker Registry Mirror 代理服务
- 管理端口与镜像代理端口均支持安装/应用设置中配置
- 应用中心“打开”入口会随管理端口自动同步
- 支持应用中心启动、停用、端口修改与重启

## 版本信息

| 项目 | 信息 |
| :--- | :--- |
| 应用名称 | KSpeeder |
| fnOS 包名 | `kspeeder` |
| 当前版本 | `0.9.2` |
| 平台 | fnOS x86_64 / ARM64 |
| 默认管理端口 | `5003` |
| 默认镜像代理端口 | `5443` |
| 原项目 | [kspeeder/docker_kspeeder](https://github.com/kspeeder/docker_kspeeder) |
| 发布者 | [Blue-Mink](https://github.com/Blue-Mink) |

## 安装方式

1. 下载 Release 中的 FPK（按架构选择）：
   - x86_64：`kspeeder-0.9.2-fnos-amd64.fpk`
   - ARM64：`kspeeder-0.9.2-fnos-arm64.fpk`
2. 在 fnOS 应用中心选择“手动安装”
3. 按向导设置端口（默认管理端口 `5003`、代理端口 `5443`）
4. 安装完成后点击“打开”进入 KSpeeder Web UI

也可以在飞牛 FnDepot 中添加本源后搜索「KSpeeder」安装。

## Docker 代理配置

安装后，将 Docker daemon 的 registry mirror 指向 KSpeeder 代理端口，例如默认端口：

```json
{
  "registry-mirrors": ["https://<fnOS-IP>:5443"]
}
```

如果在应用设置中修改了镜像代理端口，请同步修改 Docker daemon 的 registry mirror 地址。

## 更新日志（按主题归类）

### 引擎与版本同步
- 持续同步上游 iStoreEnhance / KSpeeder：v0.7.17 → v0.8.0 → v0.8.2 → v0.8.5（随 v0.8.9）→ v0.9.1 → **v0.9.2**（当前）。
- v0.9.2 主要是 ks-cli 侧改动（Scoop / Homebrew 源、发布身份校验、取消与进程组处理），引擎本体形态不变。

### 镜像下载与缓存稳定性
- v0.8.0：新增 `kspeeder download` 与智能下载网关（Python/pip、Homebrew 加速）；修复 docker manifest 镜像回源重试与 ghcr bottles 域名问题。
- v0.8.2：blob 按 100MB 分段、多候选节点并行竞速；单节点传输中断（RST/520）时自动换源续传剩余分段。
- v0.8.9：split 分段响应只切一次、资源范围与 body 长度校验、缓存失效前先 join cache owner、旧缓存自动恢复。

### 移动端与界面适配
- v0.8.7 起加入 ≤767px 移动端补丁：配置指南 Tab 竖排、镜像服务器分类 Tab 铺满、登录页二维码卡片竖排；页面边距收窄、卡片全宽。
- v0.8.9 按上游 tailwind v4 前端重适配；v0.9.2 将 549B 补丁等长重打进新二进制，390px 零横向溢出、桌面无回归。

### 端口与入口闭环
- v0.7.17 修复改管理端口后"打开"入口仍指向旧端口、旧进程按新端口无法停止、以及 `config_callback` 路径解析不一致导致服务未重启的问题；设置页回显实际端口。
- 管理端口、代理端口、`ui/config`、AppCenter 入口与实际监听端口始终保持一致。

### 安装与卸载向导
- v0.8.7 新增卸载向导：卸载时可选"保留数据"（默认）或"删除数据"。

### 图标与打包
- v0.7.17 保留原图标并补齐 fnOS 图标兼容文件；v0.8.0 按官方 squircle 圆角曲线重制。
- v0.9.2 起使用官方 fnpack 默认签名打包，包内含 `META-INF/signature.json`（RSA-SHA256）。

## 注意事项

- `5443`/自定义代理端口是 HTTPS Docker Registry Mirror 端口，HTTP 访问该端口并不是 Web 管理页面。
- Web 管理页面默认使用 HTTP 管理端口 `5003`。
- 修改端口后，应用会自动重启并同步应用中心“打开”入口。

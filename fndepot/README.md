# FnDepot 应用商店客户端

[![FPK](https://img.shields.io/badge/FPK-v0.8.48-blue)](../../releases/tag/fndepot-v0.8.48)
[![Platform](https://img.shields.io/badge/Platform-x86__64-green)](#)

飞牛 fnOS 第三方应用商店 FnDepot 的官方客户端（作者 EWEDL）：应用浏览、下载、安装与管理，支持官方源与 V1/V2 外部源、GitHub 加速代理、安装向导与依赖处理。

## 版本说明

- 官方 0.8.48 仅发布 x86 的 fdhot 增量热更包，未提供完整安装包。
- 本仓库的 `fndepot_v0.8.48_x86.fpk` 是基于官方 0.8.48 增量重打的完整 **x86** 安装件，单架构，非官方原始双架构原版。
- 早期 0.6.6 为从设备提取的官方原版双架构包（amd64 + arm64，字节未改）；如需 arm64 请使用 0.6.6。

## 安装

1. 下载 Release 中的 `fndepot_v0.8.48_x86.fpk` 与同名 `.sha256`，校验：`sha256sum -c`。
2. 飞牛应用中心 → 手动安装 FPK。
3. 打开桌面「FnDepot」入口，入口走飞牛统一网关 `/app/fndepot`，不占 TCP 端口。

## 校验

| 文件 | SHA256 |
|---|---|
| `fndepot_v0.8.48_x86.fpk` | `28319092df6655f94e97cf47bb3b16b82325fb44eab400e1654392c70d953906` |

## 来源

- 上游：EWEDLCM/FnDepot（飞牛第三方应用仓库）
- 0.8.48 更新：修复界面遮挡、修复取消安装后无法再次安装、修复依赖更新处理、签名打包。

# FnDepot 应用商店客户端

[![FPK](https://img.shields.io/badge/FPK-v0.8.48-blue)](../../releases/tag/fndepot-v0.8.48)
[![Platform](https://img.shields.io/badge/Platform-all-green)](#)

飞牛 fnOS 第三方应用商店 FnDepot 的官方客户端（作者 EWEDL）：应用浏览、下载、安装与管理，支持官方源与 V1/V2 外部源、GitHub 加速代理、安装向导与依赖处理。

## 版本说明

- 0.8.48 为官方签名的 `platform=all` 双架构完整安装包（amd64 + arm64），与官方发布字节一致，未经重打包。
- 包内含 `META-INF/signature.json` 与开发者证书，已适配 fnOS 1.2.05+ 的签名校验。

## 安装

1. 下载 Release 中的 `fndepot_v0.8.48.fpk` 与同名 `.sha256`，校验：`sha256sum -c`。
2. 飞牛应用中心 → 手动安装 FPK。
3. 打开桌面「FnDepot」入口，入口走飞牛统一网关 `/app/fndepot`，不占 TCP 端口。

## 校验

| 文件 | SHA256 |
|---|---|
| `fndepot_v0.8.48.fpk` | `a53315d25e88d6c11d5dcb2c63501a13ead4867d9ce80f3c4218148d10c9672f` |

## 来源

- 上游：EWEDLCM/FnDepot（飞牛第三方应用仓库）
- 0.8.48 更新：修复界面遮挡、修复取消安装后无法再次安装、修复依赖更新处理、签名打包（官方双架构完整包）。

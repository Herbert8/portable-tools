# 版本记录

## 2.1.0 · 2026-12-24

- 新增 zot、skopeo、duit、rusdu 和 dua-cli，共收录 49 个工具。
- 清单目录由 `tools/` 更名为 `catalog/`，各分类内按项目名排序，数字在前，忽略英文大小写。

## 2.0.0 · 2026-12-24

- 仓库由 `common-tools-extractor` 更名为 `portable-tools`。
- **不兼容变更**：移除原提取命令、配套脚本和架构配置。需要旧流程时参见[历史入口](docs/项目演化.md)。
- 迁移开发分支两套清单中的 41 个工具，按五类场景维护 Markdown，补充选型、获取与验证说明。
- 新增 rclone、dufs、miniserve，合计收录 44 个工具。

## 1.2.0 · 2025-05-02

- 支持 aarch64，调整脚本结构，新增 Helix、toybox 和 tailspin。

## 1.0.x–1.1.x

- 建立批量下载与提取流程，增加 GitHub 下载地址更新、源码构建和日志输出。

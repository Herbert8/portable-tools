# 项目规范

## Git 工作方式

### 分支策略（Git Flow）
- `main` - 正式发布，不直接提交
- `develop` - 开发主线，不直接提交
- `feature/*` - 功能分支，从 develop 分叉，完成后合回 develop
- `hotfix/*` - 紧急修复，从 main 分叉
- 始终在 feature 分支上工作

### 提交规范（约定式提交）
前缀使用英文，描述使用中文：
- `feat:` 新功能
- `fix:` 修复
- `refactor:` 重构
- `build:` 构建系统/依赖
- `chore:` 杂项维护
- `docs:` 文档

## 当前方向

用 Go 重写工具提取器，编译为单二进制。

**约束**：
- 零运行时依赖
- 配置文件使用 TOML
- 支持 x86_64 / aarch64 / Windows
- 保留 RPM 包处理能力（调系统 rpm2cpio）
- 通过 GitHub Actions 交叉编译发布
- 下载方式兼容直接 curl 和 aria2c

现有 Bash 脚本继续维护，Go 实现在单独分支开发。

## 代码风格

注释使用中文。

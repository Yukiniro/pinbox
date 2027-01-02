---
name: verify-pinbox
description: Pinbox 功能验证地图。后续每个 v0.1 功能 PR 在这里登记验证步骤，并执行 Prove It Works。
---

# verify-pinbox

这是 Pinbox 的功能验证骨架。当前已登记应用图标与打包配置、本地资料库初始化、多类型资产导入与结构化提示词、自适应瀑布流、侧栏筛选与实时检索、右侧检视器、浅暗主题、标题栏同步与基础快捷键，以及独立设置窗口与三种入口。

## 何时使用

- 实现或修改任何用户可感知的功能时
- 准备开 PR、需要证明改动可用时

## 基线命令

每个 PR 至少跑通：

```bash
make vet
make test
make cross-build
```

把命令、退出码和关键输出写进 PR 的 Verification 一节。

## 功能地图

功能条目登记在 [features/README.md](features/README.md)。

新增功能时：

1. 在地图里加一行：功能名、入口、验证步骤、期望结果
2. 按地图逐步执行，不要只截一张静态图
3. UI 改动把截图附在 PR 里，不要提交进仓库

## 当前状态

已登记应用图标、本地资料库初始化、多类型资产导入与结构化提示词、自适应瀑布流、侧栏筛选与实时检索、右侧检视器、浅暗主题、标题栏同步与基础快捷键，以及独立设置窗口与三种入口。功能改动按 [features/README.md](features/README.md) 逐步验证；基础设施 PR 仍需证明 Go 脚手架、提交规范和 Changeset 校验可用。

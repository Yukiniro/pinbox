# AGENTS.md

Pinbox 是本地优先的桌面个人资产工作台，用来整理媒体、设计参考和提示词。

## 技术栈硬边界

- 语言与 UI：Go + [MyGo](https://github.com/egoist/mygo) **v1.0.0-beta.17**（锁版本，不要擅自升级）
- 升级或重新 `go get` 时必须写明 `@v1.0.0-beta.17`；`@latest` 会解析到旧的正式版 `v0.11.1`
- 需要 Go 1.27.3 或更新版本；当前 `go.mod` 与 CI 使用 1.27.5
- 数据：本地文件夹库 + SQLite FTS5
- 视觉：Orbit 浅色 / 暗色风格
- macOS 正式发版必须走 `mygo build`

## 明确否决

- 不做 Web 应用
- 不做 Tauri v2
- 不做 WebView 混合壳
- 不做重色块界面

## 提交与版本

- 提交信息和 PR 标题必须符合 Conventional Commits，例如 `chore: init repo infra`
- 先运行 `make hooks`，让 `.githooks/commit-msg` 生效
- 每个 PR 都要带 changeset；纯工程改动可用空 changeset：`npx changeset --empty`
- 不要把截图、本地数据库（`*.db` / `*.db-wal` / `*.db-shm`）或 `shots/` 提交进仓库
- 不要 `@codex`
- 所有 PR 由 Yukiniro 自行合并

## 本地验证

```bash
make hooks
make vet
make test
make cross-build
```

功能改动按 `.cursor/skills/verify-pinbox/` 登记并执行 Prove It Works。

## pstack 四条要求

1. **Prove It Works**：本地实跑验证命令，并留下退出码和关键输出。
2. **Subtract Before Add**：先删多余抽象，再考虑新增；能用单文件或零依赖解决的，不引入新工具链。
3. **Encode Lessons in Structure**：规范尽量落进 CI 和 hook，文档只保留需要人判断的约定。
4. **Experience First**：命令、Make 目标和 CI 报错必须让人一眼知道怎么修。

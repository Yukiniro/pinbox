# REVIEW.md

审查时先看这些：

- 改动是否仍落在 Pinbox 边界内：Go + MyGo v1.0.0-beta.17、本地文件夹库 + SQLite FTS5、Orbit 浅/暗色
- 是否误入否决项：Web、Tauri v2、WebView 混合、重色块
- 提交信息和 PR 标题是否符合 Conventional Commits
- 是否带了 changeset
- 是否误提交截图、数据库或 `shots/`

## 高风险区

- 发版流程与 Changesets
- CI / GitHub Actions workflow
- 存储与迁移
- 依赖升级，尤其是 MyGo 锁版本

## UI

UI 改动必须附截图。截图放在 PR 描述或评论中，不要提交进仓库。

## 合并

所有 PR 均由 Yukiniro 自行合并。

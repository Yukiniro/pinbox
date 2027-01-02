# Pinbox

<p align="left">
  <img src="assets/icon/pinbox-icon.png" alt="Pinbox" width="96" height="96" />
</p>

本地优先的桌面个人资产工作台，用来整理媒体、设计参考和提示词。

当前已具备统一托管存储：启动即打开 Pinbox 自己的存储，侧栏固定显示「Pinbox」，设置页可查看并更改存储位置。此外还包括图片、视频、文本和提示词的导入与编辑，按可用宽度切换的 2、3、4 列瀑布流，侧栏按类型和标签筛选与顶部实时检索，右侧检视器预览与备注，以及浅色 / 暗色切换、偏好记忆和搜索、复制、关闭检视器的基础快捷键。

## 开发

需要：

- Go 1.27.3+（`go.mod` 与 CI 当前为 1.27.5）
- Node.js 22.11+（只用于 Changesets）

```bash
git clone https://github.com/Yukiniro/pinbox.git
cd pinbox
make hooks
go test -count=1 ./...
```

常用命令：

```bash
make vet
make test
make cross-build
go run ./cmd/pinbox
go run ./cmd/pinbox -library /path/to/library
```

Pinbox 把资产收进自己的托管目录，内含 `library.db`、`files/`、`manifest.json`、`backups/` 和 `cache/thumbs/`。导入文件落在 `files/<asset-id>/<原文件名>`，数据库只保存正斜杠相对路径。`backups/` 保存升级前快照，`cache/` 是可重建缓存，备份或搬家时可以跳过。存储位置 `storagePath` 和浅色 / 暗色偏好写在用户配置目录的 `Pinbox/config.json`；`storagePath` 留空时默认使用 `Pinbox/Library`。首次启动会自动创建该默认存储；之后可在设置的「存储位置」里显示或更改位置。

`github.com/egoist/mygo` 锁定为 `v1.0.0-beta.17`。macOS 正式发版走 `mygo build`。

应用图标原件在 `assets/icon/`：`pinbox-icon.svg` 是矢量稿，`pinbox-icon.png` 是 1024×1024 打包图。`mygo.json` 用已核实的字段把它接到 MyGo：`name`、`identifier`、`icon`、`main`。

## 提交与 Changeset

提交信息和 PR 标题使用 Conventional Commits，例如：

```text
chore: init repo infra
feat(library): add folder scan
```

每个 PR 都要带 changeset：

```bash
npx changeset
# 纯工程改动、不需要升版本时：
npx changeset --empty
```

合并到 `main` 后，Release workflow 只会创建或更新 Version Packages PR，用来改版本号和 `CHANGELOG.md`。它不会自动合并，也不会自动 publish 或创建 GitHub Release。

截图和本地数据库不要提交进仓库。

## License

[MIT](LICENSE)

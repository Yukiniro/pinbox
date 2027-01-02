# 干净 v1 存储基线与版本迁移

对应 issue #29。验证全新 schema v1、托管目录、软删除默认排除、升级前快照和降级拒绝。

## 入口

- `library.Create` / `library.Open`
- 资料库文件夹内的 `library.db`、`files/`、`manifest.json`、`backups/`、`cache/thumbs/`
- 偏好文件中的 `storagePath`

## 步骤

1. 运行 `go test -count=1 ./internal/library ./internal/config`
2. 新建空库，确认 `meta.schema_version = 1`、`schema_migrations` 有 `0001_init`、没有 `spaces` 表
3. 导入一张图片，确认文件落在 `files/<asset-id>/`，并写入 `file_size`、`content_hash`、`original_name`、`mime_type`
4. 把一条资产标成已删除后，确认列表、计数和搜索都不再返回它
5. 用测试迁移把库从 v1 升到 v2，确认升级前生成 `backups/library-v1-*.db`
6. 让一次升级失败，确认库恢复到升级前数据
7. 把 `schema_version` 改成高于当前应用的值，确认打开被拒绝并提示升级 Pinbox

## 期望

- 新库是干净的 v1，不兼容发布前测试库
- `kind` 为开放字符串，内置类型收敛为 `image` / `video` / `text`
- 提示词作为带 `{{name}}` 的文本资产继续可编辑、可复制
- 旧版应用遇到新库时只读和写入都拒绝打开

## 云端与实机

云端可完成单测、交叉编译和迁移回滚验证。Mac mini 上仍需用真实资料库确认导入路径和整夹复制后能打开。

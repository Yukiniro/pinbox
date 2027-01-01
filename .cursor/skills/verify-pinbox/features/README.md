# Pinbox 功能验证地图

后续每个 v0.1 功能 PR 在本表登记，并按步骤执行 Prove It Works。

| 功能 | 入口 | 验证步骤 | 期望结果 | 登记 PR |
| --- | --- | --- | --- | --- |
| 应用图标与打包配置 | `assets/icon/`、`mygo.json` | `go test -count=1 ./assets/icon`；确认 PNG 为 1024×1024、SVG 可解析；`mygo.json` 的 `icon` 指向该 PNG | 图标可读且合法；配置字段与 MyGo `v1.0.0-beta.17` 一致 |  |

登记时写清楚：

- 用户从哪里进入
- 要执行的操作顺序
- 成功时看到什么
- 失败或空状态怎么表现

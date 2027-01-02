# 右侧检视器：预览、播放、色板、标签与备注

对应 issue #6。点一张卡片后，右侧 Orbit 内嵌检视器展示该资产；可看清图片、播放本地视频、复制主色、就地改标签和备注，并填写提示词变量。

## 入口

- 打开含资产资料库后，点击中间瀑布流卡片
- 右侧预留的 `ui.InspectorOf(sess)` 检视器槽
- 检视器内「关闭检视器」；后续快捷键走 `Session.CloseInspector()` / `Session.CopyActivePrompt()`

## 步骤

1. 运行 `go test -count=1 ./internal/library ./internal/ui -run 'Color|Metadata|Inspector|ClickCard|CloseInspector'`
2. 用 `ui.NewTester` 打开含图片、视频、损坏视频和提示词的资料库
3. 点一张图片卡片，确认右侧打开，预览不是小缩略图，并能看到主色和 `#RRGGBB`
4. 点一个色值，确认剪贴板是这个色值，并出现「已复制」反馈
5. 再点另一张卡片，确认右侧换成新资产
6. 点可播放的本地 MP4，确认出现视频控件，并显示尺寸和时长；点损坏视频，确认出现「无法播放这段视频。」，不一直停在空白加载
7. 给当前资产加一个标签、去掉另一个标签、改一句备注，关闭后再打开，三处改动都还在
8. 打开带 `{{变量}}` 的提示词，填写后复制生成结果，再复制原始模板
9. 先选类型并搜索，再打开然后关闭检视器，确认筛选和搜索仍在
10. 浅色 / 暗色各看一遍检视器
11. 需要截图时：

```bash
PINBOX_SCREENSHOT_DIR=/tmp/pinbox-shots go test -count=1 ./internal/ui -run TestInspectorScreenshots
```

不要把截图或 `*.db` 提交进仓库。

## 期望

- 点卡片打开右侧检视器，再点另一张即切换；关闭后中间筛选和搜索保持原样，瀑布流扩回
- 图片和设计资产显示清晰预览；主色写入 `assets.dominant_colors`，可在检视器查看并点击复制
- 视频用 `ui/video` 原生解码播放；切换资产或关闭检视器会释放播放资源
- 标签和备注写回当前库并同步 FTS；提示词复用 `internal/library/prompt.go` 的变量填写与复制
- 空库仍不放示例资产

## 云端与实机

云端可完成单测、无头 UI 点击 / 复制 / 标签备注、损坏视频中文报错、播放资源释放、浅暗截图和交叉编译。Mac mini 仍需在解锁状态下播放真实 Saifo MP4，并在 2x HiDPI 下检查图片预览是否清楚。

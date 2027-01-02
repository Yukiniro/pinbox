# 浅暗主题持久化、macOS 标题栏外观同步与基础快捷键

对应 issue #7。外观现已迁到设置窗口「外观」，可在浅色、暗色和跟随系统之间切换；整窗立刻换肤且选中项保持软灰。偏好写入本机设置，重开后仍在。macOS 标题栏跟随当前外观。`Cmd/Ctrl+F` 聚焦搜索，`Cmd/Ctrl+Shift+C` 调用检视器的 `CopyActivePrompt()`，`Esc` 调用 `CloseInspector()`。

## 入口

- 设置窗口「外观」：跟随系统、浅色、暗色
- 顶部搜索框「搜索资产」
- 点击瀑布流卡片打开右侧检视器
- 已打开的提示词检视器，或提示词编辑器仍持有当前正文时

## 步骤

1. 运行 `go test -count=1 ./internal/config ./internal/ui -run 'Theme|Titlebar|CmdF|CopyShortcut|EscapeCloses|Appearance'`
2. 打开含资产的资料库，点一张卡片打开检视器，再在设置里选「暗色」，确认外框、侧栏、卡片、搜索栏和右侧检视器一起变暗，选中项仍是软灰，无需重启
3. 再选「浅色」，确认整窗和打开中的检视器回到浅灰外框和白色内嵌面板
4. 切到暗色后退出再打开同一 `-config`，确认仍是暗色；切回浅色再重开，确认仍是浅色
5. 按 `Cmd/Ctrl+F`，确认光标进入顶部搜索框，可直接输入
6. 点开带变量的提示词卡片，填写检视器变量后先点开输入框外，再按 `Cmd/Ctrl+Shift+C`，粘贴得到填好的结果；无变量时得到全文
7. 光标仍在检视器变量框或搜索框内时按 `Cmd/Ctrl+Shift+C`，确认不会抢走正在输入的内容；在搜索框内按系统原来的 `Cmd/Ctrl+C`，确认复制的是输入框文字
8. 先选类型，再打开检视器后按 `Esc`，确认右侧关闭、选中清空，中间筛选结果仍在
9. 需要截图时：

```bash
PINBOX_SCREENSHOT_DIR=/tmp/pinbox-shots go test -count=1 ./internal/ui -run 'TestThemeAndShortcutScreenshots|TestSettingsAppearanceScreenshots'
```

不要把截图或 `*.db` 提交进仓库。

## 期望

- 切换立刻作用于整窗和已打开的检视器；浅色 `#F4F4F5` / `#FFFFFF`，暗色 `#121214` / `#1A1A1E`
- 选中项继续用软灰，不出现高饱和亮蓝条
- `config.json` 同时记住上次资料库路径和 `"system"` / `"light"` / `"dark"`
- 搜索快捷键不依赖先点击搜索框
- 复制快捷键走 `Session.CopyActivePrompt()`，不占用 `Cmd/Ctrl+C`，输入框打字时不抢走输入
- `Esc` 走 `Session.CloseInspector()`，保存备注、释放视频并保留筛选

## 云端与实机

云端可完成单测、无头 UI 测试、交叉编译和 tester 截图。Mac mini 上仍需亲手在设置里切换浅暗、退出重开、确认暗色标题栏不再发白，并试用 `Cmd+F`、`Cmd+Shift+C` 和 `Esc`。

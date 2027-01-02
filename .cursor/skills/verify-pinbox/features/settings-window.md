# 独立设置窗口、Cmd+, 应用菜单与侧栏齿轮入口

对应 issue #16。设置是独立窗口：重复打开会聚焦已有窗口。入口有 `Cmd/Ctrl+,`、macOS 应用菜单「设置…」，以及侧栏底部齿轮。窗口里「外观」仍只读显示当前模式；「资料库」分组的目录管理见 [settings-library.md](settings-library.md)。关闭或按 `Esc` 后，主工作台的搜索、筛选、选中和检视器保持原样。侧栏底部的浅色/暗色切换仍保留，留给后续 issue 迁走。

## 入口

- 快捷键 `Cmd+,`（Windows / Linux 为 `Ctrl+,`）
- macOS 应用菜单「Pinbox → 设置…」
- 左侧栏底部齿轮按钮，标签与提示为「设置」

## 步骤

1. 运行 `go test -count=1 ./internal/ui -run 'Settings|CmdComma|SidebarGear|AppMenu'`
2. 用 `ui.NewTester` 打开含资产的资料库，确认侧栏底部仍有「浅色」「暗色」，并出现齿轮「设置」
3. 点齿轮，确认设置进入打开状态；再点一次，确认仍是同一个设置窗口
4. 按 `Cmd/Ctrl+,`，确认打开设置；再按一次，确认只聚焦、不新建
5. 检查应用菜单含 App / File / Edit / View / Window，且「设置…」绑定 `CmdOrCtrl+,`
6. 打开设置窗口视图，确认有「外观」「资料库」两组，浅色显示「浅色」和当前库名，暗色显示「暗色」；「外观」仍是只读，没有「跟随系统」
7. 先搜索「晒否」、选「图片」、点开卡片打开检视器，再打开设置并按 `Esc` 关闭，确认搜索词、类型、选中资产和检视器都还在
8. 需要截图时：

```bash
PINBOX_SCREENSHOT_DIR=/tmp/pinbox-shots go test -count=1 ./internal/ui -run TestSettingsWindowScreenshots
```

不要把截图或 `*.db` 提交进仓库。

## 期望

- 三种入口都能打开独立设置窗口；已打开时再次触发只置前聚焦
- 设置窗口沿用 Orbit 浅色 / 暗色，并同步标题栏外观记录
- 「外观」只读显示当前生效模式；「资料库」显示当前库名或「尚未打开资料库」，目录操作见 [settings-library.md](settings-library.md)
- 关闭设置不改主工作台的搜索、筛选、选中和检视器
- 侧栏中部导航和底部外观切换保持现状

## 云端与实机

云端可完成单测、无头 UI 点击 / 快捷键、菜单项、单例计数、关闭后状态保持、浅暗截图和交叉编译。Mac mini 上仍需亲手按 `Cmd+,`、点应用菜单「设置…」、点侧栏齿轮，确认真实独立窗口置前，以及关闭后工作台状态不变。

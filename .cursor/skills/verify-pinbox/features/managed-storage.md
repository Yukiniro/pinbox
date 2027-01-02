# 统一托管存储与设置页存储位置搬家

对应 issue #30。启动即打开 Pinbox 托管存储；侧栏顶部固定显示「Pinbox」；设置页「存储位置」可显示路径、在文件管理器中显示，并原子更改存储位置。

## 入口

- 启动 Pinbox：无自定义 `storagePath` 时打开或创建默认 `Pinbox/Library`
- 自定义 `storagePath` 不可达时的重新连接提示
- 左侧栏顶部固定「Pinbox」，「类型」只显示纯介质
- 设置窗口「存储位置」：「在访达中显示」、「更改存储位置…」

## 步骤

1. 运行 `go test -count=1 ./internal/library ./internal/ui -run 'Relocate|FirstLaunch|RestoreMissingCustom|SidebarHeader|SidebarShowsPureMedia|SettingsStorage|SettingsRelocate|SettingsReveal'`
2. 首次启动且默认目录不存在，确认直接进入空工作台，侧栏标题是「Pinbox」，没有「新建或选择资料库」
3. 打开含图片、视频、文本的存储，确认侧栏不出现文件夹名或原始路径；「类型」只有全部 / 图片 / 视频 / 文本（0 计数隐藏），「提示词」只作为标签出现
4. 把自定义 `storagePath` 指到不存在的目录后启动，确认提示重新连接，且不会在原位置创建空 `library.db`
5. 打开设置，确认分组名为「存储位置」，显示当前路径、「在访达中显示」和「更改存储位置…」，没有「新建资料库…」「切换资料库…」
6. 选择一个空文件夹更改存储位置，确认资产仍在、路径更新、原目录保留；选非空文件夹时当前存储不变
7. 新建带 `{{name}}` 的文本提示词或给文本加上「提示词」标签，确认变量填写和复制仍可用
8. 需要截图时：

```bash
PINBOX_SCREENSHOT_DIR=/tmp/pinbox-shots go test -count=1 ./internal/ui -run 'TestSettingsStorageScreenshots|TestWorkbenchScreenshots'
```

不要把截图或 `*.db` 提交进仓库。

## 期望

- 主界面始终以 Pinbox 托管存储为心智，不展示资料库文件夹名
- 首次启动自动得到干净空存储；自定义路径丢失时只提示重连，不覆盖建库
- 更改存储位置经过校验、checkpoint、复制、完整性与哈希核对后才切换；失败留在原位置

## 云端与实机

云端可完成单测、无头 UI、搬家回滚、浅暗截图和交叉编译。Mac mini 上仍需亲手点「在访达中显示」，并走一遍「更改存储位置…」后退出重开。

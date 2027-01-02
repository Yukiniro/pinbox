# 本地资料库初始化、切换与整目录迁移

对应 issue #2。验证新建空库、打开/切换资料库、整夹复制后重开，以及非法目录的中文错误提示。

## 入口

- 启动 Pinbox：自动打开托管存储；首次启动创建默认空存储
- 自定义 `storagePath` 不可达时提示重新连接；更改位置在设置「存储位置」
- 启动参数 `-library <文件夹>`，偏好文件可用 `-config` 或环境变量 `PINBOX_CONFIG`

## 步骤

1. 运行 `go test -count=1 ./internal/library ./internal/config ./internal/ui`
2. 确认新建空库资产数为 0，且搜索「日落」「森林」无结果
3. 写入一条真实测试资产，路径必须是 `files/...` 相对路径
4. 关闭资料库，把整个文件夹复制到新目录并删除原目录，再打开复制件
5. 打开不存在的路径、普通空文件夹、损坏的 `library.db`
6. 保存自定义 `storagePath` 后删掉该目录，确认提示重新连接，且不会创建空库
7. 用 `ui.NewTester` 覆盖：首次启动自动建库、自定义路径重连、空存储状态、含资产列表
8. 需要截图时：

```bash
PINBOX_SCREENSHOT_DIR=/tmp/pinbox-shots go test -count=1 ./internal/ui -run TestWorkbenchScreenshots
```

不要把截图或 `*.db` 提交进仓库。

## 期望

- 空库保持 0 条，不写入虚假示例
- 复制后的资料库能读出相同标题、标签、备注，并能按相对路径打开 `files/` 中的文件
- 非法/损坏目录给出中文说明，且不创建新库、不清空当前库
- 自定义存储消失后提示重新连接，不覆盖建库

## 云端与实机

云端可完成单测、无头 UI 测试、交叉编译和 tester 截图。Mac mini 上仍需用 `mygo build` 打包后亲手验证新建、切换和整夹复制打开。

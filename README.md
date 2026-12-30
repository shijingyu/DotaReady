# DotaReady · Dota 2 自动接受

**简体中文** | [English](README.en.md)

在 Dota 2 匹配时按 **F10** 开启监控。工具在前台游戏画面中识别下方的简体中文“接受”按钮，连续确认后模拟一次回车。再按 **F10** 停止。

**[下载 Windows x64 单文件 EXE](https://github.com/shijingyu/DotaReady/releases/latest/download/DotaReady.exe)** · [查看版本记录和 SHA-256 校验值](https://github.com/shijingyu/DotaReady/releases/latest)

支持 Windows 10 / 11 x64。下载后直接运行 `DotaReady.exe`，无需安装 Go、图片库或其他运行时。识别模板和程序图标已内嵌。

**界面语言和游戏语言相互独立。** 工具界面可切换简体中文和 English。游戏内目前仅识别简体中文“接受”按钮，已在 Windows 版 Dota 2 的实际匹配中验证。不支持英文游戏中的 “ACCEPT” 按钮。

## 程序主界面

![DotaReady 主界面：监控已停止，默认全局快捷键为 F10](docs/main-window.png)

在 **界面语言 / Language** 下拉框中选择 **简体中文** 或 **English**，无需重启。切换语言不会改变监控状态和快捷键。首次启动时，中文 Windows 默认显示简体中文，其他系统语言默认显示英文；之后优先使用上次选择的语言。

## 使用

1. 双击启动。每次启动都处于停止状态。默认快捷键是 **F10**，下拉列表可选 F1–F11 或 Ctrl + F1–F11。快捷键是全局的，工具打开时即占用所选键，建议避开游戏内常用按键。若注册失败，可换一个键或用界面按钮。
2. 在 Dota 2 开始匹配后按一次快捷键，或点击“开始监控”。工具可以最小化；**游戏须位于前台且弹窗可见**。建议使用无边框窗口模式。切到浏览器等其他窗口时，监控自动等待，回到游戏时继续。
3. 每 250 毫秒检查一次游戏窗口中心附近的画面。连续两次识别到按钮，并确认前台仍为同一个游戏窗口、未按住修饰键或回车后，通过 Windows SendInput 发送一次回车。不会抢焦点或移动鼠标。
4. 界面显示上次发送回车的时间。它只能确认按键已提交给 Windows，不能确认游戏已接受比赛。发送后需观察到按钮连续消失至少 2 秒，且距上次发送至少 6 秒，再允许下一次触发。切出游戏或黑屏不算弹窗消失。
5. 再按一次相同快捷键或点击“停止监控”即可停止。关闭窗口退出程序并释放快捷键。建议进入对局后停止监控。

游戏中需要识别的按钮：

![识别目标：绿色的中文“接受”按钮](accept.png)

## 范围和排查

- 仅在前台进程名称为 `dota2.exe` 时截取可见画面。图片查看器、浏览器中的示例不会触发。游戏若最小化、被遮挡、独占全屏、启用某些 HDR 或色彩滤镜，画面可能无法正确识别。
- 如果显示已发送回车但游戏没有接受，请检查手动按 Enter 是否有效。若提示发送失败，请检查游戏和工具的权限级别，优先让两者均以普通用户身份运行。
- 这是图像识别，不读取游戏状态。其他相同外观的按钮也可能触发；语言、字体或 UI 更新可能导致漏识别。首次使用请留意弹窗，必要时手动接受。请遵守游戏和平台有关自动化的规则。
- 不联网、不保存截图、不读取游戏内存、不向游戏进程注入代码。修改设置后，快捷键和语言分别保存在 `%APPDATA%\DotaReady\` 下的 `hotkey.txt` 和 `language.txt` 中，升级时保留原有快捷键。退出程序后删除对应文件即可恢复默认设置。

## 从源码构建

仅开发者需安装 Go 1.23 或更高版本。Windows 下在源码目录运行 `build.cmd`。也可在 macOS / Linux 下交叉编译：

```sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o DotaReady.exe .
```

`detect.go` 从 `accept.png` 中提取白字笔画模板。自动化测试覆盖缩放、亮度变化、负样本、连续命中、焦点切换、重复触发保护、语言选择和设置保存。

`app_windows_amd64.syso` 是已生成的图标和清单资源，正常编译无需重新生成。若更改图标或清单，可在宿主机执行：

```sh
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest app.manifest -ico app.ico -o app_windows_amd64.syso
```

## 许可与声明

项目代码采用 [MIT 许可证](LICENSE)。DotaReady 是非官方工具，与 Valve 无关联。Dota 2 商标及示例截图中的游戏界面归相应权利人所有，不包含在代码许可中。

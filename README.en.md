# DotaReady · Dota 2 Auto Accept

[简体中文](README.md) | **English**

Press **F10** while queuing in Dota 2. When DotaReady sees the green **接受** button in two consecutive frames, it presses Enter once. Press **F10** again to stop.

**[Download DotaReady.exe for Windows x64](https://github.com/shijingyu/DotaReady/releases/latest/download/DotaReady.exe)** · [Release notes and SHA-256 checksum](https://github.com/shijingyu/DotaReady/releases/latest)

Runs on Windows 10 and 11 x64. The executable includes the image template and icon. No installer, Go toolchain, or separate runtime is required.

> **Game language:** The app has an English interface, but the detector currently recognizes only the Simplified Chinese **接受** button shown below. It does not recognize the English **ACCEPT** button. The Chinese prompt has been tested in live Dota 2 matchmaking on Windows.

## Main window

![DotaReady in English, stopped, with F10 selected as the global hotkey](docs/main-window-en.png)

Choose **English** or **简体中文** under **Language / 界面语言**. The change takes effect immediately, even while monitoring, and leaves your hotkey and monitoring state intact. On first launch, DotaReady uses Simplified Chinese if the Windows display language is Chinese, and English otherwise. It remembers your selection on subsequent launches.

## Usage

1. Run `DotaReady.exe`. Monitoring is off at startup. The default global hotkey is **F10**. You can use F1–F11 or Ctrl + F1–F11. The app reserves the key while open, so avoid keys you use in the game. If registration fails, choose another key or use the button.
2. Start matchmaking, then press the hotkey or click **Start monitoring**. You can minimize DotaReady. **Keep Dota 2 in the foreground with the prompt visible.** Borderless windowed mode is recommended. Scanning pauses when you switch to another app and resumes when you switch back.
3. Every 250 ms, DotaReady checks the central area of the game window. After two consecutive matches it verifies that the same game window is still active and that Enter and the modifier keys are up. It sends one Enter press using Windows `SendInput`, without moving the pointer or stealing focus.
4. **Last action** shows when Windows received the input, not whether the game accepted the match. To avoid repeat presses, the button must disappear for at least two seconds and at least six seconds must pass since the last press. Switching away or seeing a black screen does not count as the button disappearing.
5. Press the same hotkey again or click **Stop monitoring** once you are in the match. Closing the app releases the hotkey.

The in-game button DotaReady looks for:

![Green Simplified Chinese match acceptance button](accept.png)

## Troubleshooting and privacy

- DotaReady captures visible pixels only when `dota2.exe` is in the foreground. Opening the example in a browser or image viewer will not trigger it. Minimized or obscured windows, exclusive fullscreen, HDR, and color filters can interfere with capture.
- If the app reports **Enter sent** but nothing happens, check that pressing Enter manually works. If you see **Input failed**, run the game and the app at the same privilege level, preferably as a standard user.
- Visually identical buttons can trigger detection. Font and UI updates can cause misses. Watch the prompt on your first run and accept manually if needed. Follow the game and platform rules on automation.
- The app works offline. It does not save screen captures, read game memory, or inject code. Changes are stored in `hotkey.txt` and `language.txt` under `%APPDATA%\DotaReady\`. Your existing hotkey survives upgrades. Close the app and delete the relevant file to reset that preference.

## Build from source

Developers need Go 1.23 or later. On Windows, run `build.cmd` in the repository root. To test and cross-compile on macOS or Linux:

```sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o DotaReady.exe .
```

`detect.go` extracts the white character shapes from `accept.png`. Tests cover scaling, brightness, negative examples, consecutive detections, focus changes, repeat protection, language selection, and preferences.

The prebuilt `app_windows_amd64.syso` contains the icon and application manifest. Only regenerate it if you change those resources:

```sh
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest app.manifest -ico app.ico -o app_windows_amd64.syso
```

## License

The code is released under the [MIT License](LICENSE). DotaReady is an unofficial tool and is not affiliated with Valve. The Dota 2 trademarks and game UI in the sample screenshot belong to their respective owners and are not covered by the code license.

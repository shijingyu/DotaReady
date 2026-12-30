package main

import (
	"os"
	"path/filepath"
	"strings"
)

type language int

const (
	chinese language = iota
	english
	languageCount
)

type localized [languageCount]string

var (
	languageNames    = localized{"简体中文", "English"}
	languageCodes    = localized{"zh-CN", "en"}
	appTitle         = localized{"Dota 2 自动接受", "Dota 2 Auto Accept"}
	header           = localized{"DOTA 2   /   自动接受", "DOTA 2   /   AUTO ACCEPT"}
	offLabel         = localized{"未开启", "Off"}
	onLabel          = localized{"已开启", "On"}
	hotkeyLabel      = localized{"全局快捷键", "Global hotkey"}
	languageLabel    = localized{"界面语言 / Language", "Language / 界面语言"}
	lastLabel        = localized{"上次操作", "Last action"}
	noAction         = localized{"尚未发送", "None yet"}
	sentLabel        = localized{"已发送回车", "Enter sent"}
	startLabel       = localized{"开始监控", "Start monitoring"}
	stopLabel        = localized{"停止监控", "Stop monitoring"}
	footer           = localized{"仅在 Dota 2 位于前台时识别，可最小化本工具。", "Keep Dota 2 in focus. You can minimize DotaReady."}
	hotkeyConflict   = localized{" 注册失败，可能已被占用。请选择其他快捷键。", " is unavailable. Please choose another hotkey."}
	hotkeyNotSaved   = localized{"快捷键已生效，但无法保存。下次打开时请重新设置。", "The hotkey works now, but could not be saved for next time."}
	languageNotSaved = localized{"语言已切换，但无法保存。下次打开时请重新设置。", "The language changed, but could not be saved for next time."}
	timerError       = localized{"无法启动监控计时器，请重新打开工具。", "Could not start monitoring. Please restart DotaReady."}
	instanceError    = localized{"工具已在运行或无法创建实例，请检查任务栏。", "DotaReady may already be running. Check the taskbar."}
	windowError      = localized{"初始化窗口失败。请使用 Windows 10 / 11 64 位系统。", "Could not open the window. Windows 10 or 11 x64 is required."}
)

// Keep state independent of the language, including while monitoring.
type statusID int

const (
	idle statusID = iota
	unbound
	starting
	waiting
	captureFailed
	darkFrame
	monitoring
	entered
	confirming
	releaseKeys
	sendFailed
	stateCount
)

var messages = [stateCount]struct{ title, detail localized }{
	idle:          {localized{"已停止", "Stopped"}, localized{"点击下方按钮开始监控。", "Click Start monitoring to begin."}},
	unbound:       {localized{"未绑定快捷键", "No hotkey set"}, localized{"请选择其他按键，或直接使用下方按钮。", "Choose a different hotkey or use the button below."}},
	starting:      {localized{"监控已开启", "Starting"}, localized{"正在检查前台游戏窗口。", "Checking the active window."}},
	waiting:       {localized{"等待游戏", "Waiting for Dota 2"}, localized{"请将 Dota 2 切换到前台。", "Switch to Dota 2 to resume scanning."}},
	captureFailed: {localized{"截图失败", "Capture failed"}, localized{"请尝试无边框窗口模式。", "Try borderless windowed mode."}},
	darkFrame:     {localized{"画面过暗", "Screen too dark"}, localized{"如果持续黑屏，请使用无边框窗口模式。", "If this persists, try borderless windowed mode."}},
	monitoring:    {localized{"监控中", "Monitoring"}, localized{"正在查找绿色的“接受”按钮。", "Looking for the green Chinese Accept button."}},
	entered:       {localized{"已按回车", "Enter sent"}, localized{"等待弹窗消失，不会重复按键。", "Waiting for the prompt to close."}},
	confirming:    {localized{"正在确认", "Checking prompt"}, localized{"已发现按钮，正在复核画面。", "Button detected. Checking the next frame."}},
	releaseKeys:   {localized{"等待松键", "Waiting for key release"}, localized{"请松开回车、Ctrl、Alt、Shift 或 Windows 键。", "Release Enter, Ctrl, Alt, Shift or the Windows key."}},
	sendFailed:    {localized{"发送失败", "Input failed"}, localized{"已停止，请检查游戏与工具的权限是否一致。", "Stopped. Check that both apps run at the same level."}},
}

func (l language) statusText(s statusID, key string) (string, string) {
	title, detail := messages[s].title[l], messages[s].detail[l]
	if s == idle && key != "" {
		if l == english {
			detail = "Press " + key + " or click Start monitoring."
		} else {
			detail = "按 " + key + " 或点击下方按钮开始监控。"
		}
	}
	return title, detail
}

func (l language) buttonText(running bool) string {
	if running {
		return stopLabel[l]
	}
	return startLabel[l]
}

func (l language) lastText(timestamp string) string {
	if timestamp == "" {
		return noAction[l]
	}
	return timestamp + "   " + sentLabel[l]
}

func preferredLanguage(saved string, windowsID uint16) language {
	for l, code := range languageCodes {
		if strings.EqualFold(strings.TrimSpace(saved), code) {
			return language(l)
		}
	}
	// PRIMARYLANGID(LANGID) identifies every Chinese regional variant.
	if windowsID&0x3ff == 0x04 {
		return chinese
	}
	return english
}

func configPath(name string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "DotaReady", name)
}

func saveSetting(name, value string) bool {
	path := configPath(name)
	return path != "" && os.MkdirAll(filepath.Dir(path), 0700) == nil && os.WriteFile(path, []byte(value), 0600) == nil
}

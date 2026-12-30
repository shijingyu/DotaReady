package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLanguageSelection(t *testing.T) {
	for _, tc := range []struct {
		stored string
		id     uint16
		want   language
	}{
		{"", 0x0804, chinese}, {"", 0x0404, chinese}, {"", 0x0409, english}, {"", 0x0411, english},
		{"zh-CN", 0x0409, chinese}, {"en\r\n", 0x0804, english}, {"invalid", 0x0804, chinese},
	} {
		if got := preferredLanguage(tc.stored, tc.id); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

func TestLanguageMessages(t *testing.T) {
	for l := range languageCount {
		for state := range stateCount {
			title, detail := l.statusText(state, "Ctrl + F11")
			if title == "" || detail == "" || (state == idle && !strings.Contains(detail, "Ctrl + F11")) {
				t.Errorf("missing text for %d, %d", l, state)
			}
		}
		if l.buttonText(true) == l.buttonText(false) || !strings.Contains(l.lastText("10:20:30"), "10:20:30") {
			t.Error("lost button state or timestamp")
		}
	}
	if english.buttonText(false) != "Start monitoring" || chinese.buttonText(true) != "停止监控" {
		t.Error("wrong translation")
	}
}

func TestPreferencesIndependent(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(name, dir)
	}
	if rel, err := filepath.Rel(dir, configPath("language.txt")); err != nil || !filepath.IsLocal(rel) {
		t.Fatal("test settings must be isolated")
	}
	if !saveSetting("hotkey.txt", "18") || !saveSetting("language.txt", "en") || !saveSetting("language.txt", "zh-CN") {
		t.Fatal("save failed")
	}
	for file, want := range map[string]string{"hotkey.txt": "18", "language.txt": "zh-CN"} {
		b, err := os.ReadFile(configPath(file))
		if err != nil || string(b) != want {
			t.Errorf("%s: %q, %v", file, b, err)
		}
	}
}

// Copyright (c) 2025-2026 waynegeng
// SPDX-License-Identifier: LicenseRef-MITNC-1.0

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigPathIsBesideExecutable(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	got, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(exe), "config.json")
	if got != want {
		t.Fatalf("configPath() = %q, want %q", got, want)
	}
}

func TestPortableConfigRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	legacyPath := filepath.Join(t.TempDir(), "config.json")

	cfg, err := loadConfigAt(p, legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg != defaultConfig() {
		t.Fatalf("first launch returned %+v, want defaults", cfg)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("portable config was not created: %v", err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("unexpected legacy config: %v", err)
	}

	cfg.MarginPreset = MarginWide
	cfg.Hotkeys.Center = "Ctrl+Shift+C"
	if err := saveConfigAt(p, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfigAt(p, legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != cfg {
		t.Fatalf("reloaded config = %+v, want %+v", got, cfg)
	}
}

func TestMigrateLegacyConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	legacyPath := filepath.Join(t.TempDir(), "config.json")
	legacyData := []byte(`{"margin":25,"hotkeys":{"center":"Ctrl+C","centerFixedSize":"Ctrl+Enter"}}`)
	if err := os.WriteFile(legacyPath, legacyData, 0644); err != nil {
		t.Fatal(err)
	}

	want := Config{
		MarginPreset: MarginNarrow,
		Hotkeys: HotkeyConfig{
			Center:          "Ctrl+C",
			CenterFixedSize: "Ctrl+Enter",
		},
	}
	got, err := loadConfigAt(p, legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("migrated config = %+v, want %+v", got, want)
	}
	oldData, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(oldData) != string(legacyData) {
		t.Fatal("legacy config was modified")
	}
	if err := saveConfigAt(legacyPath, defaultConfig()); err != nil {
		t.Fatal(err)
	}

	got, err = loadConfigAt(p, legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("portable config did not take precedence: %+v", got)
	}

	movedPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.Rename(p, movedPath); err != nil {
		t.Fatal(err)
	}
	got, err = loadConfigAt(movedPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("moved config = %+v, want %+v", got, want)
	}
}

func TestFormatParseHotkeyRoundTrip(t *testing.T) {
	cases := []string{
		"Alt+C",
		"Alt+Enter",
		"Ctrl+Shift+F5",
		"Win+1",
	}
	for _, s := range cases {
		mod, vk, err := parseHotkey(s)
		if err != nil {
			t.Fatalf("parseHotkey(%q): %v", s, err)
		}
		got, ok := formatHotkey(mod&^MOD_NOREPEAT, vk)
		if !ok {
			t.Fatalf("formatHotkey failed for %q", s)
		}
		mod2, vk2, err := parseHotkey(got)
		if err != nil {
			t.Fatalf("parseHotkey(%q) after format: %v", got, err)
		}
		if mod2&^MOD_NOREPEAT != mod&^MOD_NOREPEAT || vk2 != vk {
			t.Fatalf("round trip %q -> %q: mod/vk mismatch", s, got)
		}
	}
}

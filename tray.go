// Copyright (c) 2025 waynegeng
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see https://www.gnu.org/licenses/.

package main

import (
	_ "embed"
	"fmt"

	"github.com/getlantern/systray"
	"github.com/gonutz/w32/v2"
	"github.com/waynegeng/Centerist/w32ex"
)

//go:embed assets/tray_icon.ico
var icon []byte

const repo = "https://github.com/waynegeng/Centerist"

func initTray() {
	systray.Register(onReady, onExit)
}

func onReady() {
	systray.SetIcon(icon)
	systray.SetTitle("Centerist")
	systray.SetTooltip("Centerist")

	autorun, err := AutoRunEnabled()
	if err != nil {
		fmt.Printf("warn: autorun: %v\n", err)
	}

	mRepo := systray.AddMenuItem("Documentation", "")
	go func() {
		for range mRepo.ClickedCh {
			if err := w32.ShellExecute(0, "open", repo, "", "", w32.SW_SHOWNORMAL); err != nil {
				fmt.Printf("failed to launch browser: (%d), %v\n", w32.GetLastError(), err)
			}
		}
	}()

	mSettings := systray.AddMenuItem("Hotkey Settings...", "")
	go func() {
		for range mSettings.ClickedCh {
			showSettingsDialog()
		}
	}()

	systray.AddSeparator()

	cfg, _ := loadConfig()
	preset := cfg.MarginPreset

	mMargin := systray.AddMenuItem("Margin", "Window size relative to screen")
	mMarginWide := mMargin.AddSubMenuItemCheckbox("Wide (65%)", "", preset == MarginWide)
	mMarginMedium := mMargin.AddSubMenuItemCheckbox("Medium (80%)", "", preset == MarginMedium)
	mMarginNarrow := mMargin.AddSubMenuItemCheckbox("Narrow (95%)", "", preset == MarginNarrow)

	setMarginPreset := func(preset string, selected *systray.MenuItem) {
		cfg, _ := loadConfig()
		cfg.MarginPreset = preset
		if err := saveConfig(cfg); err != nil {
			showMessageBox(fmt.Sprintf("Failed to save settings: %v", err))
			return
		}

		for _, item := range []*systray.MenuItem{mMarginWide, mMarginMedium, mMarginNarrow} {
			if item == selected {
				item.Check()
			} else {
				item.Uncheck()
			}
		}
		w32ex.PostThreadMessage(mainThreadID, wmAppReload, 0, 0)
	}

	go func() {
		for range mMarginWide.ClickedCh {
			setMarginPreset(MarginWide, mMarginWide)
		}
	}()
	go func() {
		for range mMarginMedium.ClickedCh {
			setMarginPreset(MarginMedium, mMarginMedium)
		}
	}()
	go func() {
		for range mMarginNarrow.ClickedCh {
			setMarginPreset(MarginNarrow, mMarginNarrow)
		}
	}()

	systray.AddSeparator()

	mAutoRun := systray.AddMenuItemCheckbox("Run on startup", "Register this copy on this computer", autorun)
	go func() {
		for range mAutoRun.ClickedCh {
			if mAutoRun.Checked() {
				if err := AutoRunDisable(); err != nil {
					mAutoRun.SetTitle(err.Error())
					fmt.Printf("warn: autorun disable: %v\n", err)
					continue
				}
				fmt.Println("disabled autorun")
				mAutoRun.Uncheck()
			} else {
				if err := AutoRunEnable(); err != nil {
					mAutoRun.SetTitle(err.Error())
					fmt.Printf("warn: autorun enable: %v\n", err)
					continue
				}
				fmt.Println("enabled autorun")
				mAutoRun.Check()
			}

		}
	}()

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Quit", "")
	go func() {
		<-mQuit.ClickedCh
		fmt.Println("clicked Quit")
		systray.Quit()
	}()

	fmt.Println("tray ready")
}

func onExit() {
	fmt.Println("onExit invoked")
}

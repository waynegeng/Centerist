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
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/gonutz/w32/v2"
	"github.com/waynegeng/Centerist/w32ex"
)

const (
	settingsWndClass = "CenteristSettings"
	wmAppReload      = 0x8000 + 1 // WM_APP + 1

	idBtnCenter = 1001
	idBtnFixed  = 1002
	idBtnSave   = 1003
	idBtnCancel = 1004

	WH_KEYBOARD_LL = 13
)

var (
	settingsOpenFlag int32
	hBtnCenter       w32.HWND
	hBtnFixed        w32.HWND

	hHook         uintptr
	hRecordingBtn w32.HWND

	settingsWndProcCallback    = syscall.NewCallback(settingsWndProc)
	keyboardLLHookProcCallback = syscall.NewCallback(keyboardLLHookProc)
)

type kbdllhook struct {
	vkCode      uint32
	scanCode    uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

func startRecording(btn w32.HWND) {
	if hHook != 0 {
		w32ex.UnhookWindowsHookEx(hHook)
	}
	hRecordingBtn = btn
	w32.SetWindowText(btn, "Press shortcut...")
	inst := uintptr(w32.GetModuleHandle(""))
	hHook = w32ex.SetWindowsHookEx(WH_KEYBOARD_LL, keyboardLLHookProcCallback, inst, 0)
	if hHook == 0 {
		fmt.Printf("warn: SetWindowsHookEx failed: %d\n", w32.GetLastError())
		w32.SetWindowText(btn, "Failed to record")
	}
}

func keyboardLLHookProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
	if nCode >= 0 && (uint32(wParam) == w32.WM_KEYDOWN || uint32(wParam) == w32.WM_SYSKEYDOWN) {
		kbd := (*kbdllhook)(unsafe.Add(unsafe.Pointer((*byte)(nil)), int(lParam)))
		vk := int32(kbd.vkCode)
		if !isModifierVK(int(vk)) {
			mod := keyboardMods()
			if name, ok := formatHotkey(mod, int(vk)); ok {
				w32.SetWindowText(hRecordingBtn, name)
			}
			w32ex.UnhookWindowsHookEx(hHook)
			hHook = 0
			hRecordingBtn = 0
			return 1
		}
	}
	return w32ex.CallNextHookEx(hHook, nCode, wParam, lParam)
}

func isModifierVK(vk int) bool {
	switch vk {
	case w32.VK_SHIFT, w32.VK_CONTROL, w32.VK_MENU,
		w32.VK_LSHIFT, w32.VK_RSHIFT,
		w32.VK_LCONTROL, w32.VK_RCONTROL,
		w32.VK_LMENU, w32.VK_RMENU,
		w32.VK_LWIN, w32.VK_RWIN:
		return true
	}
	return false
}

func keyboardMods() int {
	mod := 0
	if int16(w32.GetKeyState(w32.VK_CONTROL)) < 0 ||
		int16(w32.GetKeyState(w32.VK_LCONTROL)) < 0 ||
		int16(w32.GetKeyState(w32.VK_RCONTROL)) < 0 {
		mod |= MOD_CONTROL
	}
	if int16(w32.GetKeyState(w32.VK_SHIFT)) < 0 ||
		int16(w32.GetKeyState(w32.VK_LSHIFT)) < 0 ||
		int16(w32.GetKeyState(w32.VK_RSHIFT)) < 0 {
		mod |= MOD_SHIFT
	}
	if int16(w32.GetKeyState(w32.VK_MENU)) < 0 ||
		int16(w32.GetKeyState(w32.VK_LMENU)) < 0 ||
		int16(w32.GetKeyState(w32.VK_RMENU)) < 0 {
		mod |= MOD_ALT
	}
	if int16(w32.GetKeyState(w32.VK_LWIN)) < 0 ||
		int16(w32.GetKeyState(w32.VK_RWIN)) < 0 {
		mod |= MOD_WIN
	}
	return mod
}

func showSettingsDialog() {
	if !atomic.CompareAndSwapInt32(&settingsOpenFlag, 0, 1) {
		return
	}

	go func() {
		runtime.LockOSThread()
		defer func() {
			atomic.StoreInt32(&settingsOpenFlag, 0)
			runtime.UnlockOSThread()
		}()

		cfg, _ := loadConfig()
		inst := w32.GetModuleHandle("")

		className, _ := syscall.UTF16PtrFromString(settingsWndClass)
		var wc w32.WNDCLASSEX
		wc.Size = uint32(unsafe.Sizeof(wc))
		wc.WndProc = settingsWndProcCallback
		wc.Instance = inst
		wc.ClassName = className
		wc.Background = w32.HBRUSH(16) // COLOR_BTNFACE + 1
		wc.Cursor = w32.LoadCursor(0, w32.MakeIntResource(w32.IDC_ARROW))
		w32.RegisterClassEx(&wc)

		hwnd := w32.CreateWindowExStr(
			0,
			settingsWndClass,
			"Centerist - Hotkey Settings",
			0x00C80000,             // WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU
			0x80000000, 0x80000000, // CW_USEDEFAULT
			430, 260,
			0, 0, inst, nil,
		)
		if hwnd == 0 {
			fmt.Printf("failed to create settings window: %d\n", w32.GetLastError())
			return
		}

		hFont := uintptr(w32.GetStockObject(w32.DEFAULT_GUI_FONT))
		setFont := func(h w32.HWND) {
			w32.SendMessage(h, 0x0030, hFont, 1) // WM_SETFONT
		}

		lbl1 := w32.CreateWindowExStr(0, "STATIC", "Center window:",
			w32.WS_CHILD|w32.WS_VISIBLE, 20, 22, 150, 20, hwnd, 0, inst, nil)
		setFont(lbl1)

		hBtnCenter = w32.CreateWindowExStr(0, "BUTTON", cfg.Hotkeys.Center,
			w32.WS_CHILD|w32.WS_VISIBLE|w32.BS_PUSHBUTTON|w32.WS_TABSTOP,
			180, 20, 220, 24, hwnd, w32.HMENU(idBtnCenter), inst, nil)
		setFont(hBtnCenter)

		lbl2 := w32.CreateWindowExStr(0, "STATIC", "Center & Resize:",
			w32.WS_CHILD|w32.WS_VISIBLE, 20, 57, 150, 20, hwnd, 0, inst, nil)
		setFont(lbl2)

		hBtnFixed = w32.CreateWindowExStr(0, "BUTTON", cfg.Hotkeys.CenterFixedSize,
			w32.WS_CHILD|w32.WS_VISIBLE|w32.BS_PUSHBUTTON|w32.WS_TABSTOP,
			180, 55, 220, 24, hwnd, w32.HMENU(idBtnFixed), inst, nil)
		setFont(hBtnFixed)

		lblHint := w32.CreateWindowExStr(0, "STATIC", "Click a button, then press the desired key combination.",
			w32.WS_CHILD|w32.WS_VISIBLE, 20, 88, 380, 48, hwnd, 0, inst, nil)
		setFont(lblHint)

		btnSave := w32.CreateWindowExStr(0, "BUTTON", "Save",
			w32.WS_CHILD|w32.WS_VISIBLE|w32.BS_PUSHBUTTON|w32.WS_TABSTOP,
			230, 185, 85, 32, hwnd, w32.HMENU(idBtnSave), inst, nil)
		setFont(btnSave)

		btnCancel := w32.CreateWindowExStr(0, "BUTTON", "Cancel",
			w32.WS_CHILD|w32.WS_VISIBLE|w32.BS_PUSHBUTTON|w32.WS_TABSTOP,
			325, 185, 85, 32, hwnd, w32.HMENU(idBtnCancel), inst, nil)
		setFont(btnCancel)

		w32.ShowWindow(hwnd, w32.SW_SHOW)
		w32.UpdateWindow(hwnd)

		var msg w32.MSG
		for w32.GetMessage(&msg, 0, 0, 0) > 0 {
			w32.TranslateMessage(&msg)
			w32.DispatchMessage(&msg)
		}
	}()
}

func settingsWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	h := w32.HWND(hwnd)
	m := uint32(msg)

	switch m {
	case w32.WM_COMMAND:
		switch int(wParam & 0xFFFF) {
		case idBtnCenter:
			startRecording(hBtnCenter)
		case idBtnFixed:
			startRecording(hBtnFixed)
		case idBtnSave:
			centerStr := w32.GetWindowText(hBtnCenter)
			fixedStr := w32.GetWindowText(hBtnFixed)

			if centerStr == "Press shortcut..." || fixedStr == "Press shortcut..." {
				w32.MessageBox(h, "Please set both hotkeys before saving.", "Centerist", w32.MB_ICONWARNING|w32.MB_OK)
				return 0
			}

			if _, _, err := parseHotkey(centerStr); err != nil {
				w32.MessageBox(h, fmt.Sprintf("Invalid center hotkey: %v", err), "Centerist", w32.MB_ICONWARNING|w32.MB_OK)
				return 0
			}
			if _, _, err := parseHotkey(fixedStr); err != nil {
				w32.MessageBox(h, fmt.Sprintf("Invalid resize hotkey: %v", err), "Centerist", w32.MB_ICONWARNING|w32.MB_OK)
				return 0
			}

			cfg := Config{
				MarginPreset: MarginMedium,
				Hotkeys: HotkeyConfig{
					Center:          centerStr,
					CenterFixedSize: fixedStr,
				},
			}
			if existingCfg, err := loadConfig(); err == nil {
				cfg.MarginPreset = existingCfg.MarginPreset
			}

			if err := saveConfig(cfg); err != nil {
				w32.MessageBox(h, fmt.Sprintf("Failed to save: %v", err), "Centerist", w32.MB_ICONERROR|w32.MB_OK)
				return 0
			}

			w32ex.PostThreadMessage(mainThreadID, wmAppReload, 0, 0)
			w32.DestroyWindow(h)

		case idBtnCancel:
			w32.DestroyWindow(h)
		}
		return 0

	case w32.WM_CLOSE:
		w32.DestroyWindow(h)
		return 0

	case w32.WM_DESTROY:
		if hHook != 0 {
			w32ex.UnhookWindowsHookEx(hHook)
			hHook = 0
		}
		w32.PostQuitMessage(0)
		return 0
	}

	return w32.DefWindowProc(h, m, wParam, lParam)
}

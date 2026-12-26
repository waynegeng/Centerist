// Copyright (c) 2025-2026 waynegeng
// Adapted for Centerist from ahmetb/RectangleWin (Apache-2.0).
// Modified by waynegeng. See NOTICE and licenses/RectangleWin-Apache-2.0.txt.
// Centerist changes only: LicenseRef-MITNC-1.0 (see LICENSE).

package main

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	AutoRunName = `Centerist`
	regKey      = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`
)

func AutoRunEnabled() (bool, error) {
	rk, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer rk.Close()

	v, _, err := rk.GetStringValue(AutoRunName)
	if errors.Is(err, registry.ErrNotExist) || errors.Is(err, registry.ErrUnexpectedType) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	return strings.EqualFold(v, exe) || strings.EqualFold(v, `"`+exe+`"`), nil
}

func AutoRunDisable() error {
	rk, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer rk.Close()

	err = rk.DeleteValue(AutoRunName)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

func AutoRunEnable() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	rk, _, err := registry.CreateKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer rk.Close()
	return rk.SetStringValue(AutoRunName, `"`+exe+`"`)
}

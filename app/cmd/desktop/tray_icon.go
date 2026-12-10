//go:build darwin || windows

package main

import (
	_ "embed" // embeds the tray's Linkwy marks, drawn from mark 26 of the Linkwy Logo Concepts Reference
)

// trayMacTemplate is the mark in one colour on a clear ground: macOS paints a template image in the menu bar's
// own colour, so the one file reads on a light and a dark bar alike.
//
//go:embed tray_mac_template.png
var trayMacTemplate []byte

// trayWindowsLight is the light-theme mark, for a light taskbar.
//
//go:embed tray_windows_light.png
var trayWindowsLight []byte

// trayWindowsDark is the dark-theme mark, for a dark taskbar: Windows swaps to it when the system turns dark.
//
//go:embed tray_windows_dark.png
var trayWindowsDark []byte

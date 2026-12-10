// Package resources holds the app's embedded assets.
package resources

import _ "embed"

// logoPng is the app's icon: the window's, the taskbar's and the tray's.
//
//go:embed icon.png
var logoPng []byte

// LogoPng returns the app icon's bytes.
func LogoPng() []byte { return logoPng }

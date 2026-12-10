package utils

import (
	"github.com/egoist/mygo/ui"
)

// Lighter returns c mixed toward white by strength, preserving its alpha.
func Lighter(c ui.Color, strength float32) ui.Color {
	lighter := c.Mix(ui.RGB(255, 255, 255), strength)
	lighter.A = c.A
	return lighter
}

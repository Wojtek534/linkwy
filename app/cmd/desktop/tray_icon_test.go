//go:build darwin || windows

package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestTrayIcons_DecodeAtTheirSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		data []byte
		side int
	}{
		{"mac template", trayMacTemplate, 44},
		{"windows light", trayWindowsLight, 64},
		{"windows dark", trayWindowsDark, 64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			img, err := png.Decode(bytes.NewReader(tt.data))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if b := img.Bounds(); b.Dx() != tt.side || b.Dy() != tt.side {
				t.Fatalf("size = %dx%d, want %dx%d", b.Dx(), b.Dy(), tt.side, tt.side)
			}
		})
	}
}

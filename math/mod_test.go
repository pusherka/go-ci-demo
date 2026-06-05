package math

import "testing"

func TestMod(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"even", 10, 3, 1},
		{"divisible", 8, 4, 0},
		{"negative", -7, 3, -1},
		{"zero", 0, 5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mod(tt.a, tt.b); got != tt.want {
				t.Errorf("Mod(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

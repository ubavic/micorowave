package oscillator

import (
	"math"
	"testing"
)

func TestTriangleWaveFiniteAtSkewEdges(t *testing.T) {
	for _, skew := range []float64{0, 0.5, 1} {
		for i := 0; i <= 100; i++ {
			v := triangleWave(float64(i)/100, skew)
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("triangleWave(%v, %v) = %v, want finite", float64(i)/100, skew, v)
			}
			if v < -1.0001 || v > 1.0001 {
				t.Fatalf("triangleWave(%v, %v) = %v, want in [-1, 1]", float64(i)/100, skew, v)
			}
		}
	}
}

func TestTriangleWaveShape(t *testing.T) {
	tests := []struct {
		t, skew, want float64
	}{
		{0, 0.5, -1},
		{0.5, 0.5, 1},
		{0, 0, 1},
		{0.5, 0, 0},
		{0, 1, -1},
		{0.5, 1, 0},
	}
	for _, tt := range tests {
		got := triangleWave(tt.t, tt.skew)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("triangleWave(%v, %v) = %v, want %v", tt.t, tt.skew, got, tt.want)
		}
	}
}

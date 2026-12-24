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

func TestWrap01(t *testing.T) {
	tests := []struct {
		in, want float64
	}{
		{0, 0},
		{0.25, 0.25},
		{1, 0},
		{1.75, 0.75},
		{800, 0},
		{-0.25, 0.75},
	}
	for _, tt := range tests {
		got := wrap01(tt.in)
		if math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("wrap01(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestPhaseAccumulatorStaysWrapped(t *testing.T) {
	o := &Oscillator{
		amplitude:  1,
		frequency:  800,
		sampleRate: 48000,
		shape:      SineShape,
	}
	buf := make([]byte, 4*4800)
	for i := 0; i < 200; i++ {
		if _, err := o.Read(buf); err != nil {
			t.Fatal(err)
		}
		if o.phaseAcc < 0 || o.phaseAcc >= 1 {
			t.Fatalf("after %d reads, phaseAcc = %v, want in [0, 1)", i+1, o.phaseAcc)
		}
	}
}

func TestSinePeriod(t *testing.T) {
	o := &Oscillator{
		amplitude:  1,
		frequency:  800,
		sampleRate: 48000,
		shape:      SineShape,
	}
	const period = 60 // 48000 / 800
	buf := make([]byte, 4*period)
	if _, err := o.Read(buf); err != nil {
		t.Fatal(err)
	}

	s0 := int16(buf[0]) | int16(buf[1])<<8
	sQuarter := int16(buf[4*15]) | int16(buf[4*15+1])<<8
	sHalf := int16(buf[4*30]) | int16(buf[4*30+1])<<8

	if s0 != 0 {
		t.Errorf("sample 0 = %d, want 0", s0)
	}
	if sQuarter < 16000 {
		t.Errorf("sample 15 (quarter) = %d, want near +full scale", sQuarter)
	}
	if sHalf > 100 || sHalf < -100 {
		t.Errorf("sample 30 (half) = %d, want near 0", sHalf)
	}
	if math.Abs(o.phaseAcc) > 1e-12 {
		t.Errorf("phaseAcc after one period = %v, want 0", o.phaseAcc)
	}
}

func TestFrequencyChangeDoesNotResetPhase(t *testing.T) {
	o := &Oscillator{
		amplitude:  1,
		frequency:  800,
		sampleRate: 48000,
		shape:      SineShape,
	}
	buf := make([]byte, 4*15)
	if _, err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	phaseBefore := o.phaseAcc
	o.SetFrequency(1600)
	if _, err := o.Read(buf[:4]); err != nil {
		t.Fatal(err)
	}
	want := wrap01(phaseBefore + 1600.0/48000.0)
	if math.Abs(o.phaseAcc-want) > 1e-12 {
		t.Fatalf("phaseAcc = %v, want %v (continued from %v)", o.phaseAcc, want, phaseBefore)
	}
}

func TestSetPhaseRoundTrip(t *testing.T) {
	o := &Oscillator{}
	tests := []struct {
		in, want float64
	}{
		{0, 0},
		{0.25, 0.25},
		{1, 0},
		{1.25, 0.25},
		{-0.25, 0.75},
		{90, 0},
	}
	for _, tt := range tests {
		o.SetPhase(tt.in)
		if got := o.Phase(); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("SetPhase(%v); Phase() = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestPhaseOffsetQuarterTurn(t *testing.T) {
	o := &Oscillator{
		amplitude:  1,
		frequency:  800,
		sampleRate: 48000,
		skew:       0.5,
		duty:       0.5,
	}
	o.SetPhase(0.25)
	buf := make([]byte, 4)

	o.shape = SineShape
	if _, err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	if s := int16(buf[0]) | int16(buf[1])<<8; s < 16000 {
		t.Errorf("sine at 90° = %d, want near +full scale", s)
	}

	o.phaseAcc = 0
	o.shape = TriangularShape
	if _, err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	if s := int16(buf[0]) | int16(buf[1])<<8; s > 100 || s < -100 {
		t.Errorf("triangle at 90° = %d, want near 0", s)
	}

	o.phaseAcc = 0
	o.shape = RectangularShape
	if _, err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	if s := int16(buf[0]) | int16(buf[1])<<8; s < 16000 {
		t.Errorf("rectangle at 90° = %d, want +full scale", s)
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

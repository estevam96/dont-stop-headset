package signal

import (
	"math"
	"testing"
	"time"
)

func TestGenerateStereoF32_Sine(t *testing.T) {
	gainDB := -60.0
	samples, err := GenerateStereoF32(Params{
		Mode:       ModeSine,
		Frequency:  30.0,
		GainDB:     gainDB,
		SampleRate: 48000,
		Duration:   300 * time.Millisecond,
		Fade:       30 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("GenerateStereoF32 failed: %v", err)
	}

	wantSamples := int(0.3*48000) * 2
	if len(samples) != wantSamples {
		t.Fatalf("len(samples) = %d, want %d", len(samples), wantSamples)
	}

	// Anti-pop check: first and last stereo frames must be exact zero.
	if samples[0] != 0 || samples[1] != 0 {
		t.Fatalf("first frame = (%v, %v), want (0, 0)", samples[0], samples[1])
	}
	n := len(samples)
	if samples[n-2] != 0 || samples[n-1] != 0 {
		t.Fatalf("last frame = (%v, %v), want (0, 0)", samples[n-2], samples[n-1])
	}

	// Peak amplitude should match -60 dBFS (= 0.001) closely.
	wantAmp := math.Pow(10.0, gainDB/20.0)
	maxAbs := 0.0
	for i := 0; i < n; i += 2 {
		if samples[i] != samples[i+1] {
			t.Fatalf("left/right mismatch at %d: %v vs %v", i, samples[i], samples[i+1])
		}
		if a := math.Abs(float64(samples[i])); a > maxAbs {
			maxAbs = a
		}
	}
	if math.Abs(maxAbs-wantAmp) > wantAmp*0.02 {
		t.Fatalf("peak amplitude = %v, want ~%v", maxAbs, wantAmp)
	}
}

func TestGenerateStereoF32_NoiseAndSilence(t *testing.T) {
	noise, err := GenerateStereoF32(Params{
		Mode:       ModeNoise,
		GainDB:     -50.0,
		SampleRate: 48000,
		Duration:   200 * time.Millisecond,
		Fade:       20 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("noise failed: %v", err)
	}
	wantAmp := math.Pow(10.0, -50.0/20.0)
	nonZero := 0
	for _, s := range noise {
		if s != 0 {
			nonZero++
		}
		if math.Abs(float64(s)) > wantAmp*1.01 {
			t.Fatalf("noise sample %v exceeds bound %v", s, wantAmp)
		}
	}
	if nonZero == 0 {
		t.Fatal("noise produced all zeros")
	}

	sil, err := GenerateStereoF32(Params{
		Mode:       ModeSilence,
		GainDB:     -75.0,
		SampleRate: 48000,
		Duration:   100 * time.Millisecond,
		Fade:       10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("silence failed: %v", err)
	}
	nonZero = 0
	for _, s := range sil {
		if s != 0 {
			nonZero++
		}
		if math.Abs(float64(s)) > 1e-4 {
			t.Fatalf("silence sample too loud: %v", s)
		}
	}
	if nonZero == 0 {
		t.Fatal("silence mode produced all zeros; needs non-zero dither")
	}
}

func TestFloat32ToLEBytesAndAudiblePulse(t *testing.T) {
	b, err := GenerateAudibleTestPulse(48000)
	if err != nil {
		t.Fatalf("GenerateAudibleTestPulse failed: %v", err)
	}
	wantBytes := int(0.3*48000) * 2 * 4
	if len(b) != wantBytes {
		t.Fatalf("len(bytes) = %d, want %d", len(b), wantBytes)
	}
}
